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

const API_BASE = (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? "http://localhost:7001";

type RequestOptions = RequestInit & {
  allowNoContent?: boolean;
};

async function request<T>(path: string, options: RequestOptions = {}): Promise<T | null> {
  const response = await fetch(`${API_BASE}${path}`, {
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

export const api = {
  getDashboard(date: string) {
    return request<Dashboard>(`/api/dashboard?date=${date}`) as Promise<Dashboard>;
  },
  getWeeklyReport(start: string) {
    return request<WeeklyReport>(`/api/reports/weekly?start=${start}`) as Promise<WeeklyReport>;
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
