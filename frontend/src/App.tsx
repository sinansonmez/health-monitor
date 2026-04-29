import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import { Card } from "./components/Card";
import { LineChart } from "./components/LineChart";
import { MonthlyTrendChart } from "./components/MonthlyTrendChart";
import { api, type Dashboard, type Exercise, type MonthlyReport, type MonthlyReportMonth, type Profile, type WeeklyReport, type WeighIn } from "./lib/api";
import { formatCalories, formatCalorieStatus, formatLongMonthYear, formatMonthYear, formatWeight, shiftDate, shortDate, todayString } from "./lib/format";

type ProfileForm = {
  age: string;
  sex: "male" | "female";
  heightCm: string;
  currentWeightKg: string;
  baselineActivity: Profile["baselineActivity"];
};

type IntakeForm = {
  date: string;
  breakfastCalories: string;
  lunchCalories: string;
  dinnerCalories: string;
  snacksCalories: string;
  notes: string;
};

type ExerciseForm = {
  date: string;
  activityType: "running" | "road_biking" | "walking" | "daily_walking" | "kettlebell" | "other_cardio";
  durationMinutes: string;
  distanceKm: string;
  stepCount: string;
  notes: string;
};

type WeighInForm = {
  date: string;
  weightKg: string;
  notes: string;
};

type MonthlyRange = 3 | 6;

const baselineActivityOptions: Array<{ value: Profile["baselineActivity"]; label: string }> = [
  { value: "sedentary", label: "Sedentary" },
  { value: "lightly_active", label: "Lightly active" },
  { value: "moderately_active", label: "Moderately active" },
  { value: "very_active", label: "Very active" },
  { value: "extra_active", label: "Extra active" },
];

const activityTypeOptions: Array<{ value: ExerciseForm["activityType"]; label: string }> = [
  { value: "running", label: "Running" },
  { value: "road_biking", label: "Road biking" },
  { value: "walking", label: "Walking" },
  { value: "daily_walking", label: "Daily walking" },
  { value: "kettlebell", label: "Kettlebell" },
  { value: "other_cardio", label: "Other cardio" },
];

const emptyIntakeForm: IntakeForm = {
  date: todayString(),
  breakfastCalories: "0",
  lunchCalories: "0",
  dinnerCalories: "0",
  snacksCalories: "0",
  notes: "",
};

function usesDistance(activityType: ExerciseForm["activityType"]) {
  return activityType === "running" || activityType === "road_biking" || activityType === "walking";
}

function usesStepCount(activityType: ExerciseForm["activityType"]) {
  return activityType === "daily_walking";
}

function formatActivityType(activityType: ExerciseForm["activityType"]) {
  const label = activityTypeOptions.find((option) => option.value === activityType)?.label;
  return label ?? activityType.replace(/_/g, " ");
}

function formatExerciseMeta(exercise: Exercise) {
  if (exercise.activityType === "daily_walking" && exercise.stepCount) {
    return `${exercise.stepCount.toLocaleString()} steps`;
  }

  const details = [`${exercise.durationMinutes} min`];
  if (exercise.distanceKm) {
    details.push(`${exercise.distanceKm} km`);
  }
  return details.join(" • ");
}

function escapeCsvValue(value: string) {
  return `"${value.replace(/"/g, '""')}"`;
}

function buildWeeklyReportCsv(report: WeeklyReport) {
  const header = ["Date", "Intake", "Burn", "Status", "Expected", "Actual"];
  const rows = report.days.map((day) => [
    day.date,
    formatCalories(day.intakeCalories),
    formatCalories(day.totalBurnCalories),
    formatCalorieStatus(day.deficitCalories),
    formatWeight(day.expectedWeightKg),
    formatWeight(day.actualWeightKg),
  ]);

  return [header, ...rows]
    .map((row) => row.map((value) => escapeCsvValue(value)).join(","))
    .join("\n");
}

function downloadWeeklyReportCsv(report: WeeklyReport) {
  const endDate = shiftDate(report.startDate, 6);
  const blob = new Blob(["\uFEFF", buildWeeklyReportCsv(report)], { type: "text/csv;charset=utf-8" });
  downloadBlob(blob, `weekly-report-${report.startDate}-to-${endDate}.csv`);
}

function downloadBlob(blob: Blob, filename: string) {
  const objectUrl = URL.createObjectURL(blob);
  const link = document.createElement("a");

  link.href = objectUrl;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
}

function formatSignedCalories(value: number | null | undefined) {
  if (value === null || value === undefined) {
    return "--";
  }

  const rounded = Math.round(value);
  if (rounded === 0) {
    return "0 kcal";
  }

  return `${rounded > 0 ? "+" : "-"}${Math.abs(rounded).toLocaleString()} kcal`;
}

function formatWeightDelta(value: number | null | undefined) {
  if (value === null || value === undefined) {
    return "--";
  }

  if (value === 0) {
    return "0.0 kg";
  }

  return `${value > 0 ? "+" : "-"}${Math.abs(value).toFixed(1)} kg`;
}

function buildMonthlyComparison(current: MonthlyReportMonth | null, previous: MonthlyReportMonth | null) {
  if (!current || !previous) {
    return null;
  }

  return {
    intake: current.totalIntakeCalories - previous.totalIntakeCalories,
    burn: current.totalBurnCalories - previous.totalBurnCalories,
    net: current.netCalories - previous.netCalories,
    weightChange:
      current.weightChangeKg === null || previous.weightChangeKg === null
        ? null
        : current.weightChangeKg - previous.weightChangeKg,
  };
}

function App() {
  const today = todayString();
  const [selectedDate, setSelectedDate] = useState(today);
  const [reportStart, setReportStart] = useState(shiftDate(today, -6));
  const [monthlyRange, setMonthlyRange] = useState<MonthlyRange>(3);
  const [dashboard, setDashboard] = useState<Dashboard | null>(null);
  const [report, setReport] = useState<WeeklyReport | null>(null);
  const [monthlyReport, setMonthlyReport] = useState<MonthlyReport | null>(null);
  const [selectedWeighIn, setSelectedWeighIn] = useState<WeighIn | null>(null);
  const [busy, setBusy] = useState(true);
  const [submitting, setSubmitting] = useState<string | null>(null);
  const [editingIntake, setEditingIntake] = useState(false);
  const [editingExerciseId, setEditingExerciseId] = useState<number | null>(null);
  const [editingWeighIn, setEditingWeighIn] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [profileForm, setProfileForm] = useState<ProfileForm>({
    age: "",
    sex: "male",
    heightCm: "",
    currentWeightKg: "",
    baselineActivity: "moderately_active",
  });
  const [intakeForm, setIntakeForm] = useState<IntakeForm>({
    ...emptyIntakeForm,
    date: selectedDate,
  });
  const [exerciseForm, setExerciseForm] = useState<ExerciseForm>({
    date: today,
    activityType: "running",
    durationMinutes: "",
    distanceKm: "",
    stepCount: "",
    notes: "",
  });
  const [weighInForm, setWeighInForm] = useState<WeighInForm>({
    date: today,
    weightKg: "",
    notes: "",
  });

  useEffect(() => {
    void refresh();
  }, [selectedDate, reportStart, monthlyRange]);

  useEffect(() => {
    if (dashboard?.profile) {
      setProfileForm({
        age: String(dashboard.profile.age),
        sex: dashboard.profile.sex,
        heightCm: String(dashboard.profile.heightCm),
        currentWeightKg: String(dashboard.profile.currentWeightKg),
        baselineActivity: dashboard.profile.baselineActivity,
      });
    }

    if (dashboard?.intake) {
      setIntakeForm({
        date: dashboard.intake.date,
        breakfastCalories: String(dashboard.intake.breakfastCalories),
        lunchCalories: String(dashboard.intake.lunchCalories),
        dinnerCalories: String(dashboard.intake.dinnerCalories),
        snacksCalories: String(dashboard.intake.snacksCalories),
        notes: dashboard.intake.notes,
      });
    } else {
      setIntakeForm({
        date: selectedDate,
        breakfastCalories: "0",
        lunchCalories: "0",
        dinnerCalories: "0",
        snacksCalories: "0",
        notes: "",
      });
    }

    setExerciseForm((current) => ({ ...current, date: selectedDate }));
    setWeighInForm(
      selectedWeighIn
        ? {
            date: selectedWeighIn.date,
            weightKg: String(selectedWeighIn.weightKg),
            notes: selectedWeighIn.notes,
          }
        : {
            date: selectedDate,
            weightKg: "",
            notes: "",
          },
    );
  }, [dashboard, selectedDate, selectedWeighIn]);

  async function refresh() {
    setBusy(true);
    setError(null);
    try {
      const [nextDashboard, nextReport, nextMonthlyReport, nextWeighIns] = await Promise.all([
        api.getDashboard(selectedDate),
        api.getWeeklyReport(reportStart),
        api.getMonthlyReport(selectedDate, monthlyRange),
        api.getWeighIns(selectedDate, selectedDate),
      ]);
      setDashboard(nextDashboard);
      setReport(nextReport);
      setMonthlyReport(nextMonthlyReport);
      setSelectedWeighIn(nextWeighIns[0] ?? null);
    } catch (fetchError) {
      setError(fetchError instanceof Error ? fetchError.message : "Unable to load health data.");
    } finally {
      setBusy(false);
    }
  }

  async function downloadAllDataCsv() {
    setSubmitting("export-all");
    setError(null);
    try {
      const blob = await api.getAllDataCsv();
      downloadBlob(blob, `health-monitor-export-${today}.csv`);
    } catch (exportError) {
      setError(exportError instanceof Error ? exportError.message : "Unable to export CSV.");
    } finally {
      setSubmitting(null);
    }
  }

  async function submitProfile(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitting("profile");
    setError(null);
    try {
      await api.saveProfile({
        age: Number(profileForm.age),
        sex: profileForm.sex,
        heightCm: Number(profileForm.heightCm),
        currentWeightKg: Number(profileForm.currentWeightKg),
        baselineActivity: profileForm.baselineActivity,
      });
      await refresh();
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "Unable to save profile.");
    } finally {
      setSubmitting(null);
    }
  }

  async function submitIntake(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitting(editingIntake ? "edit-intake" : "intake");
    setError(null);
    try {
      await api.saveIntakeDay({
        date: intakeForm.date,
        breakfastCalories: Number(intakeForm.breakfastCalories),
        lunchCalories: Number(intakeForm.lunchCalories),
        dinnerCalories: Number(intakeForm.dinnerCalories),
        snacksCalories: Number(intakeForm.snacksCalories),
        notes: intakeForm.notes,
      });
      setEditingIntake(false);
      await refresh();
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "Unable to save intake.");
    } finally {
      setSubmitting(null);
    }
  }

  function startIntakeEdit() {
    if (!dashboard?.intake) {
      return;
    }
    setEditingIntake(true);
    setIntakeForm({
      date: dashboard.intake.date,
      breakfastCalories: String(dashboard.intake.breakfastCalories),
      lunchCalories: String(dashboard.intake.lunchCalories),
      dinnerCalories: String(dashboard.intake.dinnerCalories),
      snacksCalories: String(dashboard.intake.snacksCalories),
      notes: dashboard.intake.notes,
    });
  }

  function cancelIntakeEdit() {
    setEditingIntake(false);
    if (dashboard?.intake) {
      setIntakeForm({
        date: dashboard.intake.date,
        breakfastCalories: String(dashboard.intake.breakfastCalories),
        lunchCalories: String(dashboard.intake.lunchCalories),
        dinnerCalories: String(dashboard.intake.dinnerCalories),
        snacksCalories: String(dashboard.intake.snacksCalories),
        notes: dashboard.intake.notes,
      });
      return;
    }
    setIntakeForm({
      date: selectedDate,
      breakfastCalories: "0",
      lunchCalories: "0",
      dinnerCalories: "0",
      snacksCalories: "0",
      notes: "",
    });
  }

  async function submitExercise(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const isEditing = editingExerciseId !== null;
    setSubmitting(isEditing ? `edit-exercise-${editingExerciseId}` : "exercise");
    setError(null);
    try {
      const stepBasedActivity = usesStepCount(exerciseForm.activityType);
      const payload = {
        date: exerciseForm.date,
        activityType: exerciseForm.activityType,
        durationMinutes: stepBasedActivity ? 0 : Number(exerciseForm.durationMinutes),
        distanceKm: usesDistance(exerciseForm.activityType) && exerciseForm.distanceKm ? Number(exerciseForm.distanceKm) : null,
        stepCount: stepBasedActivity && exerciseForm.stepCount ? Number(exerciseForm.stepCount) : null,
        notes: exerciseForm.notes,
      };

      if (editingExerciseId === null) {
        await api.createExercise(payload);
      } else {
        await api.updateExercise(editingExerciseId, payload);
      }

      setExerciseForm((current) => ({
        ...current,
        date: selectedDate,
        durationMinutes: "",
        distanceKm: "",
        stepCount: "",
        notes: "",
      }));
      setEditingExerciseId(null);
      await refresh();
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "Unable to save exercise.");
    } finally {
      setSubmitting(null);
    }
  }

  function editExerciseEntry(exercise: Exercise) {
    setEditingExerciseId(exercise.id);
    setExerciseForm({
      date: exercise.date,
      activityType: exercise.activityType,
      durationMinutes: exercise.activityType === "daily_walking" ? "" : String(exercise.durationMinutes),
      distanceKm: exercise.distanceKm === null ? "" : String(exercise.distanceKm),
      stepCount: exercise.stepCount === null ? "" : String(exercise.stepCount),
      notes: exercise.notes,
    });
  }

  function cancelExerciseEdit() {
    setEditingExerciseId(null);
    setExerciseForm((current) => ({
      ...current,
      date: selectedDate,
      durationMinutes: "",
      distanceKm: "",
      stepCount: "",
      notes: "",
    }));
  }

  async function deleteExerciseEntry(exercise: Exercise) {
    setSubmitting(`delete-exercise-${exercise.id}`);
    setError(null);
    try {
      await api.deleteExercise(exercise.id);
      await refresh();
    } catch (deleteError) {
      setError(deleteError instanceof Error ? deleteError.message : "Unable to delete exercise.");
    } finally {
      setSubmitting(null);
    }
  }

  async function submitWeighIn(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitting(editingWeighIn ? "edit-weigh" : "weigh");
    setError(null);
    try {
      await api.saveWeighIn({
        date: weighInForm.date,
        weightKg: Number(weighInForm.weightKg),
        notes: weighInForm.notes,
      });
      setEditingWeighIn(false);
      await refresh();
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "Unable to save weigh-in.");
    } finally {
      setSubmitting(null);
    }
  }

  function startWeighInEdit() {
    setEditingWeighIn(true);
    if (selectedWeighIn) {
      setWeighInForm({
        date: selectedWeighIn.date,
        weightKg: String(selectedWeighIn.weightKg),
        notes: selectedWeighIn.notes,
      });
      return;
    }
    setWeighInForm({
      date: selectedDate,
      weightKg: "",
      notes: "",
    });
  }

  function cancelWeighInEdit() {
    setEditingWeighIn(false);
    if (selectedWeighIn) {
      setWeighInForm({
        date: selectedWeighIn.date,
        weightKg: String(selectedWeighIn.weightKg),
        notes: selectedWeighIn.notes,
      });
      return;
    }
    setWeighInForm({
      date: selectedDate,
      weightKg: "",
      notes: "",
    });
  }

  const metricSummary = dashboard?.summary;
  const exerciseUsesDistance = usesDistance(exerciseForm.activityType);
  const exerciseUsesStepCount = usesStepCount(exerciseForm.activityType);
  const chartPoints =
    dashboard?.trend.map((day) => ({
      label: shortDate(day.date),
      expected: day.expectedWeightKg,
      actual: day.actualWeightKg,
    })) ?? [];
  const monthlyTrendPoints =
    monthlyReport?.dailyTrend.map((day) => ({
      date: day.date,
      expected: day.expectedWeightKg,
      actual: day.actualWeightKg,
      netCalories: -day.deficitCalories,
      isMonthStart: day.date.endsWith("-01"),
    })) ?? [];
  const monthlyMonths = monthlyReport?.months ?? [];
  const latestMonth = monthlyMonths.length > 0 ? monthlyMonths[monthlyMonths.length - 1] : null;
  const previousMonth = monthlyMonths.length > 1 ? monthlyMonths[monthlyMonths.length - 2] : null;
  const monthlyComparison = buildMonthlyComparison(latestMonth, previousMonth);

  return (
    <main className="px-4 py-6 text-[color:var(--ink)] sm:px-6 lg:px-10">
      <div className="mx-auto max-w-7xl">
        <header className="mb-6 overflow-hidden rounded-[36px] border border-[color:var(--line)] bg-[linear-gradient(135deg,rgba(255,255,255,0.86),rgba(247,220,205,0.72))] p-6 shadow-[0_24px_80px_rgba(25,22,17,0.08)]">
          <div className="flex flex-col gap-5 lg:flex-row lg:items-end lg:justify-between">
            <div className="max-w-2xl">
              <p className="text-xs font-semibold uppercase tracking-[0.28em] text-[color:var(--muted)]">Health monitor</p>
              <h1 className="mt-3 text-4xl font-semibold tracking-tight text-[color:var(--ink)] sm:text-5xl">
                Daily energy balance without the noise.
              </h1>
              <p className="mt-4 max-w-xl text-sm leading-6 text-[color:var(--muted)] sm:text-base">
                Track meals, workouts, and weigh-ins on one local dashboard. The app estimates maintenance calories,
                daily calorie status, and how your expected trend compares with reality.
              </p>
            </div>

            <div className="grid gap-3 rounded-[28px] border border-white/70 bg-white/60 p-4 sm:grid-cols-2 lg:grid-cols-[1fr_1fr_auto]">
              <label className="grid gap-2 text-sm">
                <span className="font-medium text-[color:var(--muted)]">Focus date</span>
                <div className="flex gap-2">
                  <button
                    type="button"
                    onClick={() => setSelectedDate(shiftDate(selectedDate, -1))}
                    className="rounded-2xl border border-[color:var(--line)] bg-white/80 px-3 py-2 text-sm font-semibold"
                  >
                    Yesterday
                  </button>
                  <button
                    type="button"
                    onClick={() => setSelectedDate(today)}
                    className="rounded-2xl border border-[color:var(--line)] bg-white/80 px-3 py-2 text-sm font-semibold"
                  >
                    Today
                  </button>
                </div>
                <input
                  type="date"
                  value={selectedDate}
                  onChange={(event) => setSelectedDate(event.target.value)}
                  className="rounded-2xl border border-[color:var(--line)] bg-white/80 px-3 py-2"
                />
              </label>
              <label className="grid gap-2 text-sm">
                <span className="font-medium text-[color:var(--muted)]">Weekly view starts</span>
                <input
                  type="date"
                  value={reportStart}
                  onChange={(event) => setReportStart(event.target.value)}
                  className="rounded-2xl border border-[color:var(--line)] bg-white/80 px-3 py-2"
                />
              </label>
              <div className="grid content-end gap-2 text-sm">
                <span className="font-medium text-[color:var(--muted)]">All data</span>
                <button
                  type="button"
                  onClick={() => void downloadAllDataCsv()}
                  disabled={submitting === "export-all"}
                  className="rounded-2xl border border-[color:var(--line)] bg-[color:var(--ink)] px-4 py-2 text-sm font-semibold text-white transition hover:bg-[rgba(25,22,17,0.84)] disabled:cursor-not-allowed disabled:opacity-60"
                >
                  {submitting === "export-all" ? "Exporting..." : "Export all CSV"}
                </button>
              </div>
            </div>
          </div>
        </header>

        {error ? (
          <div className="mb-5 rounded-3xl border border-[rgba(212,106,58,0.3)] bg-[rgba(255,240,233,0.9)] px-4 py-3 text-sm text-[color:var(--ink)]">
            {error}
          </div>
        ) : null}

        <section className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          <MetricCard label="Intake" value={formatCalories(metricSummary?.intakeCalories)} tone="soft" />
          <MetricCard label="Exercise Burn" value={formatCalories(metricSummary?.exerciseCalories)} tone="teal" />
          <MetricCard label="Energy Status" value={formatCalorieStatus(metricSummary?.deficitCalories)} tone="amber" />
          <MetricCard label="Expected Weight" value={formatWeight(metricSummary?.expectedWeightKg)} tone="strong" />
        </section>

        <section className="mt-5 grid gap-5 xl:grid-cols-[1.25fr_0.95fr]">
          <Card title="Trend" eyebrow="Expected vs actual" className="min-h-[380px]">
            {busy ? (
              <LoadingPanel />
            ) : (
              <div className="space-y-4">
                <LineChart points={chartPoints} />
                <div className="grid gap-3 sm:grid-cols-3">
                  <MiniStat label="Maintenance" value={formatCalories(metricSummary?.maintenanceCalories)} />
                  <MiniStat label="Total Burn" value={formatCalories(metricSummary?.totalBurnCalories)} />
                  <MiniStat label="Latest Weigh-In" value={formatWeight(dashboard?.latestWeighIn?.weightKg)} />
                </div>
              </div>
            )}
          </Card>

          <Card title="Exercises" eyebrow={selectedDate}>
            {busy ? (
              <LoadingPanel />
            ) : dashboard?.exercises.length ? (
              <div className="space-y-3">
                {dashboard.exercises.map((exercise) => (
                  <div
                    key={exercise.id}
                    className="rounded-[24px] border border-[color:var(--line)] bg-[color:var(--surface-strong)] px-4 py-3"
                  >
                    <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                      <div className="min-w-0">
                        <p className="text-base font-semibold text-[color:var(--ink)]">{formatActivityType(exercise.activityType)}</p>
                        <p className="break-words text-sm text-[color:var(--muted)]">{formatExerciseMeta(exercise)}</p>
                      </div>
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="self-start rounded-full bg-[rgba(15,118,110,0.12)] px-3 py-1 text-sm font-semibold text-[color:var(--teal)] sm:self-auto">
                          {formatCalories(exercise.caloriesBurned)}
                        </span>
                        <button
                          type="button"
                          onClick={() => editExerciseEntry(exercise)}
                          className="rounded-full border border-[color:var(--line)] bg-white px-3 py-1 text-sm font-semibold text-[color:var(--ink)] transition hover:bg-[rgba(25,22,17,0.05)]"
                          aria-label={`Edit ${formatActivityType(exercise.activityType)} exercise`}
                        >
                          Edit
                        </button>
                        <button
                          type="button"
                          onClick={() => void deleteExerciseEntry(exercise)}
                          disabled={submitting === `delete-exercise-${exercise.id}`}
                          className="rounded-full border border-[rgba(212,106,58,0.24)] bg-white px-3 py-1 text-sm font-semibold text-[color:var(--accent)] transition hover:bg-[rgba(212,106,58,0.08)] disabled:cursor-not-allowed disabled:opacity-60"
                          aria-label={`Delete ${formatActivityType(exercise.activityType)} exercise`}
                        >
                          {submitting === `delete-exercise-${exercise.id}` ? "Deleting..." : "Delete"}
                        </button>
                      </div>
                    </div>
                    {exercise.notes ? <p className="mt-2 break-words text-sm text-[color:var(--muted)]">{exercise.notes}</p> : null}
                  </div>
                ))}
              </div>
            ) : (
              <EmptyState text="No exercise logged for this date yet." />
            )}
          </Card>
        </section>

        <section className="mt-5 grid gap-5 lg:grid-cols-2 xl:grid-cols-4">
          <Card title="Profile" eyebrow="Required for estimates">
            <form className="space-y-3" onSubmit={submitProfile}>
              <div className="grid grid-cols-2 gap-3">
                <Field label="Age">
                  <input
                    type="number"
                    min="10"
                    value={profileForm.age}
                    onChange={(event) => setProfileForm((current) => ({ ...current, age: event.target.value }))}
                    className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                  />
                </Field>
                <Field label="Sex">
                  <select
                    value={profileForm.sex}
                    onChange={(event) => setProfileForm((current) => ({ ...current, sex: event.target.value as ProfileForm["sex"] }))}
                    className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                  >
                    <option value="male">Male</option>
                    <option value="female">Female</option>
                  </select>
                </Field>
              </div>

              <div className="grid grid-cols-2 gap-3">
                <Field label="Height (cm)">
                  <input
                    type="number"
                    min="100"
                    value={profileForm.heightCm}
                    onChange={(event) => setProfileForm((current) => ({ ...current, heightCm: event.target.value }))}
                    className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                  />
                </Field>
                <Field label="Current weight (kg)">
                  <input
                    type="number"
                    step="0.1"
                    min="20"
                    value={profileForm.currentWeightKg}
                    onChange={(event) => setProfileForm((current) => ({ ...current, currentWeightKg: event.target.value }))}
                    className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                  />
                </Field>
              </div>

              <Field label="Baseline activity">
                <select
                  value={profileForm.baselineActivity}
                  onChange={(event) =>
                    setProfileForm((current) => ({
                      ...current,
                      baselineActivity: event.target.value as Profile["baselineActivity"],
                    }))
                  }
                  className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                >
                  {baselineActivityOptions.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
              </Field>

              <button className="rounded-full bg-[color:var(--ink)] px-4 py-2 text-sm font-semibold text-white" disabled={submitting === "profile"}>
                {submitting === "profile" ? "Saving..." : "Save profile"}
              </button>
            </form>
          </Card>

          <Card title="Daily Intake" eyebrow={selectedDate}>
            <form className="space-y-3" onSubmit={submitIntake}>
              {dashboard?.intake ? (
                <div className="flex items-center justify-between gap-3 rounded-2xl border border-[rgba(212,106,58,0.16)] bg-[rgba(212,106,58,0.06)] px-3 py-2 text-sm text-[color:var(--muted)]">
                  <span>{editingIntake ? "Editing intake for this date." : "This date already has an intake entry."}</span>
                  {editingIntake ? (
                    <button
                      type="button"
                      onClick={cancelIntakeEdit}
                      className="rounded-full border border-[color:var(--line)] bg-white px-3 py-1 text-xs font-semibold text-[color:var(--ink)]"
                    >
                      Cancel
                    </button>
                  ) : (
                    <button
                      type="button"
                      onClick={startIntakeEdit}
                      className="rounded-full border border-[color:var(--line)] bg-white px-3 py-1 text-xs font-semibold text-[color:var(--ink)]"
                    >
                      Edit intake
                    </button>
                  )}
                </div>
              ) : null}
              <Field label="Date">
                <input
                  type="date"
                  value={intakeForm.date}
                  onChange={(event) => setIntakeForm((current) => ({ ...current, date: event.target.value }))}
                  className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                />
              </Field>
              <div className="grid grid-cols-2 gap-3">
                <MealInput label="Breakfast" value={intakeForm.breakfastCalories} onChange={(value) => setIntakeForm((current) => ({ ...current, breakfastCalories: value }))} />
                <MealInput label="Lunch" value={intakeForm.lunchCalories} onChange={(value) => setIntakeForm((current) => ({ ...current, lunchCalories: value }))} />
                <MealInput label="Dinner" value={intakeForm.dinnerCalories} onChange={(value) => setIntakeForm((current) => ({ ...current, dinnerCalories: value }))} />
                <MealInput label="Snacks" value={intakeForm.snacksCalories} onChange={(value) => setIntakeForm((current) => ({ ...current, snacksCalories: value }))} />
              </div>

              <Field label="Notes">
                <textarea
                  rows={3}
                  value={intakeForm.notes}
                  onChange={(event) => setIntakeForm((current) => ({ ...current, notes: event.target.value }))}
                  className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                />
              </Field>

              <div className="rounded-2xl bg-[rgba(212,106,58,0.08)] px-3 py-2 text-sm text-[color:var(--muted)]">
                Total:{" "}
                {formatCalories(
                  Number(intakeForm.breakfastCalories || 0) +
                    Number(intakeForm.lunchCalories || 0) +
                    Number(intakeForm.dinnerCalories || 0) +
                    Number(intakeForm.snacksCalories || 0),
                )}
              </div>

              <div className="flex flex-wrap gap-3">
                <button
                  className="rounded-full bg-[color:var(--accent)] px-4 py-2 text-sm font-semibold text-white"
                  disabled={submitting === "intake" || submitting === "edit-intake"}
                >
                  {submitting === "intake" || submitting === "edit-intake" ? "Saving..." : editingIntake ? "Save changes" : "Save intake"}
                </button>
                {editingIntake ? (
                  <button
                    type="button"
                    onClick={cancelIntakeEdit}
                    className="rounded-full border border-[color:var(--line)] bg-white px-4 py-2 text-sm font-semibold text-[color:var(--ink)]"
                  >
                    Cancel edit
                  </button>
                ) : null}
              </div>
            </form>
          </Card>

          <Card title="Log Exercise" eyebrow="Calories burned">
            <form className="space-y-3" onSubmit={submitExercise}>
              {editingExerciseId !== null ? (
                <div className="rounded-2xl border border-[rgba(15,118,110,0.2)] bg-[rgba(15,118,110,0.08)] px-3 py-2 text-sm text-[color:var(--muted)]">
                  Editing exercise #{editingExerciseId}. Save changes or cancel to return to a new entry.
                </div>
              ) : null}
              <Field label="Date">
                <input
                  type="date"
                  value={exerciseForm.date}
                  onChange={(event) => setExerciseForm((current) => ({ ...current, date: event.target.value }))}
                  className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                />
              </Field>
              <Field label="Activity type">
                <select
                  value={exerciseForm.activityType}
                  onChange={(event) => {
                    const nextActivityType = event.target.value as ExerciseForm["activityType"];
                    setExerciseForm((current) => ({
                      ...current,
                      activityType: nextActivityType,
                      durationMinutes: usesStepCount(nextActivityType) ? "" : current.durationMinutes,
                      distanceKm: usesDistance(nextActivityType) ? current.distanceKm : "",
                      stepCount: usesStepCount(nextActivityType) ? current.stepCount : "",
                    }));
                  }}
                  className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                >
                  {activityTypeOptions.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
              </Field>

              {exerciseUsesStepCount ? (
                <div className="space-y-2">
                  <Field label="Steps">
                    <input
                      type="number"
                      min="1"
                      step="1"
                      value={exerciseForm.stepCount}
                      onChange={(event) => setExerciseForm((current) => ({ ...current, stepCount: event.target.value }))}
                      className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                    />
                  </Field>
                  <p className="text-xs leading-5 text-[color:var(--muted)]">
                    Daily walking estimates calories from your steps using your saved height and current weight.
                  </p>
                </div>
              ) : (
                <div className={`grid gap-3 ${exerciseUsesDistance ? "grid-cols-2" : "grid-cols-1"}`}>
                  <Field label="Duration (min)">
                    <input
                      type="number"
                      min="1"
                      value={exerciseForm.durationMinutes}
                      onChange={(event) => setExerciseForm((current) => ({ ...current, durationMinutes: event.target.value }))}
                      className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                    />
                  </Field>
                  {exerciseUsesDistance ? (
                    <Field label="Distance (km)">
                      <input
                        type="number"
                        step="0.1"
                        min="0"
                        value={exerciseForm.distanceKm}
                        onChange={(event) => setExerciseForm((current) => ({ ...current, distanceKm: event.target.value }))}
                        className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                      />
                    </Field>
                  ) : null}
                </div>
              )}

              <Field label="Notes">
                <textarea
                  rows={3}
                  value={exerciseForm.notes}
                  onChange={(event) => setExerciseForm((current) => ({ ...current, notes: event.target.value }))}
                  className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                />
              </Field>

              <div className="flex flex-wrap gap-3">
                <button
                  className="rounded-full bg-[color:var(--teal)] px-4 py-2 text-sm font-semibold text-white"
                  disabled={submitting === "exercise" || submitting === `edit-exercise-${editingExerciseId}`}
                >
                  {submitting === "exercise" || submitting === `edit-exercise-${editingExerciseId}` ? "Saving..." : editingExerciseId !== null ? "Save changes" : "Log exercise"}
                </button>
                {editingExerciseId !== null ? (
                  <button
                    type="button"
                    onClick={cancelExerciseEdit}
                    className="rounded-full border border-[color:var(--line)] bg-white px-4 py-2 text-sm font-semibold text-[color:var(--ink)]"
                  >
                    Cancel edit
                  </button>
                ) : null}
              </div>
            </form>
          </Card>

          <Card title="Morning Weigh-In" eyebrow="Actual weight">
            <form className="space-y-3" onSubmit={submitWeighIn}>
              {selectedWeighIn ? (
                <div className="flex items-center justify-between gap-3 rounded-2xl border border-[rgba(185,133,18,0.18)] bg-[rgba(185,133,18,0.08)] px-3 py-2 text-sm text-[color:var(--muted)]">
                  <span>{editingWeighIn ? "Editing the weigh-in for this date." : "This date already has a weigh-in entry."}</span>
                  {editingWeighIn ? (
                    <button
                      type="button"
                      onClick={cancelWeighInEdit}
                      className="rounded-full border border-[color:var(--line)] bg-white px-3 py-1 text-xs font-semibold text-[color:var(--ink)]"
                    >
                      Cancel
                    </button>
                  ) : (
                    <button
                      type="button"
                      onClick={startWeighInEdit}
                      className="rounded-full border border-[color:var(--line)] bg-white px-3 py-1 text-xs font-semibold text-[color:var(--ink)]"
                    >
                      Edit weigh-in
                    </button>
                  )}
                </div>
              ) : null}
              <Field label="Date">
                <input
                  type="date"
                  value={weighInForm.date}
                  onChange={(event) => setWeighInForm((current) => ({ ...current, date: event.target.value }))}
                  className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                />
              </Field>
              <Field label="Weight (kg)">
                <input
                  type="number"
                  step="0.1"
                  min="20"
                  value={weighInForm.weightKg}
                  onChange={(event) => setWeighInForm((current) => ({ ...current, weightKg: event.target.value }))}
                  className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                />
              </Field>
              <Field label="Notes">
                <textarea
                  rows={3}
                  value={weighInForm.notes}
                  onChange={(event) => setWeighInForm((current) => ({ ...current, notes: event.target.value }))}
                  className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
                />
              </Field>

              <div className="flex flex-wrap gap-3">
                <button
                  className="rounded-full bg-[color:var(--gold)] px-4 py-2 text-sm font-semibold text-white"
                  disabled={submitting === "weigh" || submitting === "edit-weigh"}
                >
                  {submitting === "weigh" || submitting === "edit-weigh" ? "Saving..." : editingWeighIn ? "Save changes" : "Save weigh-in"}
                </button>
                {editingWeighIn ? (
                  <button
                    type="button"
                    onClick={cancelWeighInEdit}
                    className="rounded-full border border-[color:var(--line)] bg-white px-4 py-2 text-sm font-semibold text-[color:var(--ink)]"
                  >
                    Cancel edit
                  </button>
                ) : null}
              </div>
            </form>
          </Card>
        </section>

        <section className="mt-5 grid gap-5 lg:grid-cols-[1.1fr_0.9fr]">
          <Card title="Weekly Report" eyebrow={report ? `${report.startDate} to ${shiftDate(report.startDate, 6)}` : "7 days"}>
            {busy ? (
              <LoadingPanel />
            ) : report?.days.length ? (
              <div className="space-y-3">
                <div className="flex justify-end">
                  <button
                    type="button"
                    onClick={() => downloadWeeklyReportCsv(report)}
                    className="rounded-full border border-[color:var(--line)] bg-white px-4 py-2 text-sm font-semibold text-[color:var(--ink)]"
                  >
                    Export CSV
                  </button>
                </div>

                <div className="overflow-x-auto">
                  <table className="min-w-full border-separate border-spacing-y-2">
                    <thead className="text-left text-xs uppercase tracking-[0.16em] text-[color:var(--muted)]">
                      <tr>
                        <th className="px-3">Date</th>
                        <th className="px-3">Intake</th>
                        <th className="px-3">Burn</th>
                        <th className="px-3">Status</th>
                        <th className="px-3">Expected</th>
                        <th className="px-3">Actual</th>
                      </tr>
                    </thead>
                    <tbody>
                      {report.days.map((day) => (
                        <tr key={day.date} className="rounded-2xl bg-white/70 text-sm">
                          <td className="rounded-l-2xl px-3 py-3 font-semibold">{shortDate(day.date)}</td>
                          <td className="px-3 py-3">{formatCalories(day.intakeCalories)}</td>
                          <td className="px-3 py-3">{formatCalories(day.totalBurnCalories)}</td>
                          <td className="px-3 py-3">{formatCalorieStatus(day.deficitCalories)}</td>
                          <td className="px-3 py-3">{formatWeight(day.expectedWeightKg)}</td>
                          <td className="rounded-r-2xl px-3 py-3">{formatWeight(day.actualWeightKg)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            ) : (
              <EmptyState text="No report data yet. Save a profile and start logging days." />
            )}
          </Card>

          <Card title="Coaching Notes" eyebrow="Built-in suggestions">
            <div className="space-y-3 text-sm leading-6 text-[color:var(--muted)]">
              <Suggestion
                title="Keep your profile current"
                text="Maintenance and exercise estimates depend on body weight. Saving morning weigh-ins keeps the next calculations closer to reality."
              />
              <Suggestion
                title="Use distance when it matters"
                text="Running and cycling estimates improve when both duration and distance are present because the app derives a speed-based MET value."
              />
              <Suggestion
                title="Look at trend, not one day"
                text="Daily water retention can mask a calorie deficit. Compare the expected and actual lines across at least a week before adjusting assumptions."
              />
            </div>
          </Card>
        </section>

        <section className="mt-5">
          <Card
            title="Monthly Trends"
            eyebrow={monthlyReport ? `${formatMonthYear(monthlyReport.startDate)} to ${formatLongMonthYear(monthlyReport.endDate)}` : "Last 3 months"}
            className="overflow-hidden"
          >
            <div className="space-y-5">
              <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
                <div className="max-w-2xl space-y-1">
                  <p className="text-sm font-medium text-[color:var(--ink)]">Long-range energy balance</p>
                  <p className="text-sm leading-6 text-[color:var(--muted)]">
                    Compare month-over-month calorie balance, logging coverage, and how your actual scale trend tracks against the expected line.
                  </p>
                </div>

                <div className="inline-flex rounded-full border border-[color:var(--line)] bg-white/80 p-1">
                  {[3, 6].map((option) => (
                    <button
                      key={option}
                      type="button"
                      onClick={() => setMonthlyRange(option as MonthlyRange)}
                      className={`rounded-full px-4 py-2 text-sm font-semibold transition ${
                        monthlyRange === option
                          ? "bg-[color:var(--ink)] text-white"
                          : "text-[color:var(--muted)] hover:bg-[rgba(25,22,17,0.06)]"
                      }`}
                    >
                      Last {option} months
                    </button>
                  ))}
                </div>
              </div>

              {busy ? (
                <LoadingPanel />
              ) : (
                <>
                  <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
                    <ComparisonStat
                      label="Intake vs previous"
                      value={monthlyComparison ? formatSignedCalories(monthlyComparison.intake) : "--"}
                      hint={latestMonth && previousMonth ? `${formatMonthYear(latestMonth.startDate)} vs ${formatMonthYear(previousMonth.startDate)}` : "Need two months of data"}
                    />
                    <ComparisonStat
                      label="Burn vs previous"
                      value={monthlyComparison ? formatSignedCalories(monthlyComparison.burn) : "--"}
                      hint="Maintenance plus logged exercise"
                    />
                    <ComparisonStat
                      label="Net vs previous"
                      value={monthlyComparison ? formatSignedCalories(monthlyComparison.net) : "--"}
                      hint="Logged intake minus burn"
                    />
                    <ComparisonStat
                      label="Weight-change delta"
                      value={monthlyComparison ? formatWeightDelta(monthlyComparison.weightChange) : "--"}
                      hint="Actual change only"
                    />
                  </div>

                  <MonthlyTrendChart points={monthlyTrendPoints} />

                  <div className="overflow-x-auto">
                    <table className="min-w-full border-separate border-spacing-y-2">
                      <thead className="text-left text-xs uppercase tracking-[0.16em] text-[color:var(--muted)]">
                        <tr>
                          <th className="px-3">Month</th>
                          <th className="px-3">Coverage</th>
                          <th className="px-3">Intake</th>
                          <th className="px-3">Exercise</th>
                          <th className="px-3">Burn</th>
                          <th className="px-3">Net</th>
                          <th className="px-3">Weight</th>
                        </tr>
                      </thead>
                      <tbody>
                        {monthlyReport?.months.map((month) => (
                          <tr key={month.label} className="align-top rounded-2xl bg-white/70 text-sm">
                            <td className="rounded-l-2xl px-3 py-3">
                              <p className="font-semibold text-[color:var(--ink)]">{formatLongMonthYear(month.startDate)}</p>
                              <p className="mt-1 text-xs text-[color:var(--muted)]">
                                {month.startDate} to {month.endDate}
                              </p>
                            </td>
                            <td className="px-3 py-3">
                              <p className="font-medium text-[color:var(--ink)]">{month.daysLogged} logged days</p>
                              <p className="mt-1 text-xs text-[color:var(--muted)]">{month.weighInCount} weigh-ins</p>
                            </td>
                            <td className="px-3 py-3">
                              <p>{formatCalories(month.totalIntakeCalories)}</p>
                              <p className="mt-1 text-xs text-[color:var(--muted)]">avg {formatCalories(month.averageDailyIntakeCalories)}</p>
                            </td>
                            <td className="px-3 py-3">
                              <p>{formatCalories(month.totalExerciseCalories)}</p>
                              <p className="mt-1 text-xs text-[color:var(--muted)]">logged movement</p>
                            </td>
                            <td className="px-3 py-3">
                              <p>{formatCalories(month.totalBurnCalories)}</p>
                              <p className="mt-1 text-xs text-[color:var(--muted)]">avg {formatCalories(month.averageDailyBurnCalories)}</p>
                            </td>
                            <td className="px-3 py-3">
                              <p className={month.netCalories > 0 ? "text-[color:var(--accent)]" : month.netCalories < 0 ? "text-[color:var(--teal)]" : ""}>
                                {formatSignedCalories(month.netCalories)}
                              </p>
                              <p className="mt-1 text-xs text-[color:var(--muted)]">avg {formatSignedCalories(month.averageDailyNetCalories)}</p>
                            </td>
                            <td className="rounded-r-2xl px-3 py-3">
                              <p>
                                {formatWeight(month.startWeightKg)} to {formatWeight(month.endWeightKg)}
                              </p>
                              <p className="mt-1 text-xs text-[color:var(--muted)]">{formatWeightDelta(month.weightChangeKg)}</p>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                </>
              )}
            </div>
          </Card>
        </section>
      </div>
    </main>
  );
}

function MetricCard({ label, value, tone }: { label: string; value: string; tone: "soft" | "teal" | "amber" | "strong" }) {
  const tones = {
    soft: "bg-white/70",
    teal: "bg-[rgba(15,118,110,0.12)]",
    amber: "bg-[rgba(185,133,18,0.14)]",
    strong: "bg-[rgba(25,22,17,0.92)] text-white",
  };

  return (
    <div className={`rounded-[28px] border border-[color:var(--line)] px-5 py-4 shadow-[0_12px_30px_rgba(25,22,17,0.05)] ${tones[tone]}`}>
      <p className={`text-xs font-semibold uppercase tracking-[0.18em] ${tone === "strong" ? "text-white/60" : "text-[color:var(--muted)]"}`}>{label}</p>
      <p className={`mt-3 text-3xl font-semibold tracking-tight ${tone === "strong" ? "text-white" : "text-[color:var(--ink)]"}`}>{value}</p>
    </div>
  );
}

function MiniStat({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-[24px] border border-[color:var(--line)] bg-white/80 px-4 py-3">
      <p className="text-xs font-semibold uppercase tracking-[0.16em] text-[color:var(--muted)]">{label}</p>
      <p className="mt-1 text-lg font-semibold text-[color:var(--ink)]">{value}</p>
    </div>
  );
}

function ComparisonStat({ label, value, hint }: { label: string; value: string; hint: string }) {
  return (
    <div className="rounded-[24px] border border-[color:var(--line)] bg-[color:var(--surface-strong)] px-4 py-3">
      <p className="text-xs font-semibold uppercase tracking-[0.16em] text-[color:var(--muted)]">{label}</p>
      <p className="mt-2 text-2xl font-semibold tracking-tight text-[color:var(--ink)]">{value}</p>
      <p className="mt-2 text-xs leading-5 text-[color:var(--muted)]">{hint}</p>
    </div>
  );
}

function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="grid gap-2 text-sm">
      <span className="font-medium text-[color:var(--muted)]">{label}</span>
      {children}
    </label>
  );
}

function MealInput({ label, value, onChange }: { label: string; value: string; onChange: (value: string) => void }) {
  return (
    <Field label={label}>
      <input
        type="number"
        min="0"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        className="w-full rounded-2xl border border-[color:var(--line)] bg-white px-3 py-2"
      />
    </Field>
  );
}

function LoadingPanel() {
  return (
    <div className="flex min-h-40 items-center justify-center text-sm text-[color:var(--muted)]">
      Loading...
    </div>
  );
}

function EmptyState({ text }: { text: string }) {
  return (
    <div className="flex min-h-40 items-center justify-center rounded-[24px] border border-dashed border-[color:var(--line)] text-sm text-[color:var(--muted)]">
      {text}
    </div>
  );
}

function Suggestion({ title, text }: { title: string; text: string }) {
  return (
    <div className="rounded-[24px] border border-[color:var(--line)] bg-white/70 px-4 py-3">
      <p className="font-semibold text-[color:var(--ink)]">{title}</p>
      <p className="mt-1">{text}</p>
    </div>
  );
}

export default App;
