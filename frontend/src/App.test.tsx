import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App";

const dashboardResponse = {
  date: "2026-04-06",
  profile: {
    age: 34,
    sex: "male",
    heightCm: 180,
    currentWeightKg: 78,
    baselineActivity: "moderately_active",
    updatedAt: "2026-04-06T08:00:00Z",
  },
  intake: {
    date: "2026-04-06",
    breakfastCalories: 300,
    lunchCalories: 600,
    dinnerCalories: 700,
    snacksCalories: 200,
    notes: "",
    totalCalories: 1800,
    updatedAt: "2026-04-06T12:00:00Z",
  },
  exercises: [],
  summary: {
    date: "2026-04-06",
    intakeCalories: 1800,
    exerciseCalories: 400,
    maintenanceCalories: 2700,
    totalBurnCalories: 3100,
    deficitCalories: 1300,
    expectedWeightKg: 77.4,
    actualWeightKg: 77.8,
  },
  latestWeighIn: {
    id: 1,
    date: "2026-04-06",
    weightKg: 77.8,
    notes: "",
    createdAt: "2026-04-06T06:30:00Z",
  },
  trend: [
    {
      date: "2026-04-05",
      intakeCalories: 2000,
      exerciseCalories: 100,
      maintenanceCalories: 2700,
      totalBurnCalories: 2800,
      deficitCalories: 800,
      expectedWeightKg: 77.6,
      actualWeightKg: 77.9,
    },
    {
      date: "2026-04-06",
      intakeCalories: 1800,
      exerciseCalories: 400,
      maintenanceCalories: 2700,
      totalBurnCalories: 3100,
      deficitCalories: 1300,
      expectedWeightKg: 77.4,
      actualWeightKg: 77.8,
    },
  ],
};

const reportResponse = {
  startDate: "2026-03-31",
  days: [dashboardResponse.summary],
};

describe("App", () => {
  beforeEach(() => {
    globalThis.fetch = vi.fn((input: RequestInfo | URL) => {
      const url = String(input);
      if (url.includes("/api/dashboard")) {
        return Promise.resolve(new Response(JSON.stringify(dashboardResponse), { status: 200 }));
      }
      if (url.includes("/api/reports/weekly")) {
        return Promise.resolve(new Response(JSON.stringify(reportResponse), { status: 200 }));
      }
      return Promise.reject(new Error(`Unhandled request ${url}`));
    }) as typeof fetch;
  });

  it("renders dashboard metrics from the API", async () => {
    render(<App />);

    expect(await screen.findByText("Daily energy balance without the noise.")).toBeInTheDocument();
    expect((await screen.findAllByText("Deficit 1,300 kcal")).length).toBeGreaterThan(0);
    expect(await screen.findByRole("button", { name: "Export CSV" })).toBeInTheDocument();
    expect(await screen.findByDisplayValue("78")).toBeInTheDocument();
    expect((await screen.findAllByText("77.4 kg")).length).toBeGreaterThan(0);
  });
});
