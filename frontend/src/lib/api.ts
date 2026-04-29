export type Profile = {
  age: number;
  sex: "male" | "female";
  heightCm: number;
  currentWeightKg: number;
  baselineActivity: "sedentary" | "lightly_active" | "moderately_active" | "very_active" | "extra_active";
  updatedAt: string;
};

export type Exercise = {
  id: number;
  date: string;
  activityType: "running" | "road_biking" | "walking" | "daily_walking" | "kettlebell" | "other_cardio";
  durationMinutes: number;
  distanceKm: number | null;
  stepCount: number | null;
  notes: string;
  caloriesBurned: number;
  createdAt: string;
};

export type IntakeDay = {
  date: string;
  breakfastCalories: number;
  lunchCalories: number;
  dinnerCalories: number;
  snacksCalories: number;
  notes: string;
  totalCalories: number;
  updatedAt: string;
};

export type WeighIn = {
  id: number;
  date: string;
  weightKg: number;
  notes: string;
  createdAt: string;
};

export type DailySummary = {
  date: string;
  intakeCalories: number;
  exerciseCalories: number;
  maintenanceCalories: number;
  totalBurnCalories: number;
  deficitCalories: number;
  expectedWeightKg: number | null;
  actualWeightKg: number | null;
};

export type Dashboard = {
  date: string;
  profile: Profile | null;
  intake: IntakeDay | null;
  exercises: Exercise[];
  summary: DailySummary;
  latestWeighIn: WeighIn | null;
  trend: DailySummary[];
};

export type WeeklyReport = {
  startDate: string;
  days: DailySummary[];
};

export type MonthlyReportMonth = {
  label: string;
  startDate: string;
  endDate: string;
  daysLogged: number;
  weighInCount: number;
  totalIntakeCalories: number;
  totalExerciseCalories: number;
  totalBurnCalories: number;
  netCalories: number;
  averageDailyIntakeCalories: number;
  averageDailyBurnCalories: number;
  averageDailyNetCalories: number;
  startWeightKg: number | null;
  endWeightKg: number | null;
  weightChangeKg: number | null;
};

export type MonthlyReport = {
  startDate: string;
  endDate: string;
  months: MonthlyReportMonth[];
  dailyTrend: DailySummary[];
};

function normalizeApiBase(value: string | undefined) {
  const trimmed = value?.trim();
  if (!trimmed) {
    return "";
  }

  if (/^https?:\/\//i.test(trimmed)) {
    return trimmed.replace(/\/+$/, "");
  }

  if (trimmed.startsWith("/")) {
    return trimmed.replace(/\/+$/, "");
  }

  return `http://${trimmed.replace(/\/+$/, "")}`;
}

const API_BASE = normalizeApiBase(import.meta.env.VITE_API_BASE_URL as string | undefined);

function apiUrl(path: string) {
  return API_BASE ? (API_BASE.startsWith("/") ? `${API_BASE}${path}` : new URL(path, `${API_BASE}/`).toString()) : path;
}

type RequestOptions = RequestInit & {
  allowNoContent?: boolean;
};

async function request<T>(path: string, options: RequestOptions = {}): Promise<T | null> {
  const url = apiUrl(path);
  const response = await fetch(url, {
    headers: {
      "Content-Type": "application/json",
      ...(options.headers ?? {}),
    },
    ...options,
  });

  if (response.status === 204 && options.allowNoContent) {
    return null;
  }

  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { error?: string } | null;
    throw new Error(body?.error ?? `Request failed with status ${response.status}`);
  }

  return (await response.json()) as T;
}

async function requestBlob(path: string): Promise<Blob> {
  const response = await fetch(apiUrl(path));

  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { error?: string } | null;
    throw new Error(body?.error ?? `Request failed with status ${response.status}`);
  }

  return response.blob();
}

export const api = {
  getDashboard(date: string) {
    return request<Dashboard>(`/api/dashboard?date=${date}`) as Promise<Dashboard>;
  },
  getWeeklyReport(start: string) {
    return request<WeeklyReport>(`/api/reports/weekly?start=${start}`) as Promise<WeeklyReport>;
  },
  getWeighIns(start: string, end: string) {
    return request<WeighIn[]>(`/api/weigh-ins?start=${start}&end=${end}`) as Promise<WeighIn[]>;
  },
  getMonthlyReport(start: string, months: number) {
    return request<MonthlyReport>(`/api/reports/monthly?start=${start}&months=${months}`) as Promise<MonthlyReport>;
  },
  getAllDataCsv() {
    return requestBlob("/api/export.csv");
  },
  saveProfile(payload: Omit<Profile, "updatedAt">) {
    return request<Profile>("/api/profile", {
      method: "PUT",
      body: JSON.stringify(payload),
    }) as Promise<Profile>;
  },
  saveIntakeDay(payload: Omit<IntakeDay, "totalCalories" | "updatedAt">) {
    return request<IntakeDay>("/api/intake-days", {
      method: "POST",
      body: JSON.stringify(payload),
    }) as Promise<IntakeDay>;
  },
  createExercise(payload: Omit<Exercise, "id" | "caloriesBurned" | "createdAt">) {
    return request<Exercise>("/api/exercises", {
      method: "POST",
      body: JSON.stringify(payload),
    }) as Promise<Exercise>;
  },
  updateExercise(id: number, payload: Omit<Exercise, "id" | "caloriesBurned" | "createdAt">) {
    return request<Exercise>(`/api/exercises/${id}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }) as Promise<Exercise>;
  },
  async deleteExercise(id: number) {
    await request<null>(`/api/exercises/${id}`, {
      method: "DELETE",
      allowNoContent: true,
    });
  },
  saveWeighIn(payload: Omit<WeighIn, "id" | "createdAt">) {
    return request<WeighIn>("/api/weigh-ins", {
      method: "POST",
      body: JSON.stringify(payload),
    }) as Promise<WeighIn>;
  },
};
