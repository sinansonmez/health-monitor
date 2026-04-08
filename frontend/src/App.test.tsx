import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App";
import { LineChart } from "./components/LineChart";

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

const exerciseResponse = {
  id: 7,
  date: "2026-04-06",
  activityType: "running" as const,
  durationMinutes: 32,
  distanceKm: 5.6,
  stepCount: null,
  notes: "Tempo run",
  caloriesBurned: 410,
  createdAt: "2026-04-06T07:10:00Z",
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

  it("renders a responsive trend chart without a forced horizontal scroll width", async () => {
    render(<App />);

    const chart = await screen.findByRole("img", { name: "Expected weight versus actual weight" });
    expect(chart).toHaveClass("w-full");
    expect(chart).not.toHaveClass("min-w-[620px]");
    expect(chart.parentElement).not.toHaveClass("overflow-x-auto");
  });

  it("plots identical one-decimal values at the same height", () => {
    const { container } = render(
      <LineChart
        points={[
          { label: "Apr 5", expected: 64.76, actual: 64.84 },
          { label: "Apr 6", expected: 64.94, actual: null },
        ]}
      />,
    );

    const circles = container.querySelectorAll("circle");
    expect(circles).toHaveLength(3);
    expect(circles[0]?.getAttribute("cy")).toBe(circles[1]?.getAttribute("cy"));
  });

  it("renders smooth curve commands for multi-point trend lines", () => {
    const { container } = render(
      <LineChart
        points={[
          { label: "Apr 4", expected: 78.4, actual: 78.7 },
          { label: "Apr 5", expected: 78.1, actual: 78.5 },
          { label: "Apr 6", expected: 77.8, actual: 78.0 },
        ]}
      />,
    );

    const paths = container.querySelectorAll("path");
    expect(paths[0]?.getAttribute("d")).toContain("C");
    expect(paths[1]?.getAttribute("d")).toContain("C");
  });

  it("deletes an exercise from the exercises section", async () => {
    const user = userEvent.setup();
    let currentDashboard = {
      ...dashboardResponse,
      exercises: [exerciseResponse],
      summary: {
        ...dashboardResponse.summary,
        exerciseCalories: exerciseResponse.caloriesBurned,
        totalBurnCalories: dashboardResponse.summary.maintenanceCalories + exerciseResponse.caloriesBurned,
        deficitCalories: dashboardResponse.summary.maintenanceCalories + exerciseResponse.caloriesBurned - dashboardResponse.intake.totalCalories,
      },
    };

    globalThis.fetch = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url.includes("/api/dashboard")) {
        return Promise.resolve(new Response(JSON.stringify(currentDashboard), { status: 200 }));
      }
      if (url.includes("/api/reports/weekly")) {
        return Promise.resolve(new Response(JSON.stringify(reportResponse), { status: 200 }));
      }
      if (url.endsWith("/api/exercises/7") && init?.method === "DELETE") {
        currentDashboard = {
          ...currentDashboard,
          exercises: [],
          summary: {
            ...currentDashboard.summary,
            exerciseCalories: 0,
            totalBurnCalories: dashboardResponse.summary.maintenanceCalories,
            deficitCalories: dashboardResponse.summary.maintenanceCalories - dashboardResponse.intake.totalCalories,
          },
        };
        return Promise.resolve(new Response(null, { status: 204 }));
      }
      return Promise.reject(new Error(`Unhandled request ${url}`));
    }) as typeof fetch;

    render(<App />);

    expect(await screen.findByText("Tempo run")).toBeInTheDocument();
    await user.click(await screen.findByRole("button", { name: "Delete Running exercise" }));

    await waitFor(() => {
      expect(screen.queryByText("Tempo run")).not.toBeInTheDocument();
    });
    expect(globalThis.fetch).toHaveBeenCalledWith(
      expect.stringContaining("/api/exercises/7"),
      expect.objectContaining({ method: "DELETE" }),
    );
  });
});
