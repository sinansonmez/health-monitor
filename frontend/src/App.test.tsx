import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App";
import { LineChart } from "./components/LineChart";
import { shiftDate, todayString } from "./lib/format";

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

const monthlyReportResponse = {
  startDate: "2026-02-01",
  endDate: "2026-04-30",
  months: [
    {
      label: "2026-02",
      startDate: "2026-02-01",
      endDate: "2026-02-28",
      daysLogged: 12,
      weighInCount: 3,
      totalIntakeCalories: 54000,
      totalExerciseCalories: 2800,
      totalBurnCalories: 78200,
      netCalories: -1400,
      averageDailyIntakeCalories: 1928.6,
      averageDailyBurnCalories: 2792.9,
      averageDailyNetCalories: -50,
      startWeightKg: 79.4,
      endWeightKg: 78.7,
      weightChangeKg: -0.7,
    },
    {
      label: "2026-03",
      startDate: "2026-03-01",
      endDate: "2026-03-31",
      daysLogged: 18,
      weighInCount: 4,
      totalIntakeCalories: 58200,
      totalExerciseCalories: 3200,
      totalBurnCalories: 82600,
      netCalories: -900,
      averageDailyIntakeCalories: 1877.4,
      averageDailyBurnCalories: 2664.5,
      averageDailyNetCalories: -29,
      startWeightKg: 78.6,
      endWeightKg: 78.0,
      weightChangeKg: -0.6,
    },
    {
      label: "2026-04",
      startDate: "2026-04-01",
      endDate: "2026-04-30",
      daysLogged: 6,
      weighInCount: 2,
      totalIntakeCalories: 12300,
      totalExerciseCalories: 940,
      totalBurnCalories: 16500,
      netCalories: -400,
      averageDailyIntakeCalories: 410,
      averageDailyBurnCalories: 550,
      averageDailyNetCalories: -13.3,
      startWeightKg: 77.9,
      endWeightKg: 77.6,
      weightChangeKg: -0.3,
    },
  ],
  dailyTrend: [
    {
      date: "2026-04-01",
      intakeCalories: 1800,
      exerciseCalories: 250,
      maintenanceCalories: 2700,
      totalBurnCalories: 2950,
      deficitCalories: 1150,
      expectedWeightKg: 77.8,
      actualWeightKg: 77.9,
    },
    {
      date: "2026-04-02",
      intakeCalories: 1900,
      exerciseCalories: 0,
      maintenanceCalories: 2700,
      totalBurnCalories: 2700,
      deficitCalories: 800,
      expectedWeightKg: 77.7,
      actualWeightKg: null,
    },
    {
      date: "2026-04-03",
      intakeCalories: 2100,
      exerciseCalories: 120,
      maintenanceCalories: 2700,
      totalBurnCalories: 2820,
      deficitCalories: 720,
      expectedWeightKg: 77.6,
      actualWeightKg: 77.6,
    },
  ],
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
  const selectedDate = todayString();
  const yesterday = shiftDate(selectedDate, -1);
  const selectedDayWeighIn = {
    id: 1,
    date: selectedDate,
    weightKg: 77.8,
    notes: "",
    createdAt: "2026-04-18T06:30:00Z",
  };

  beforeEach(() => {
    Object.defineProperty(URL, "createObjectURL", {
      value: vi.fn(() => "blob:health-export"),
      configurable: true,
    });
    Object.defineProperty(URL, "revokeObjectURL", {
      value: vi.fn(),
      configurable: true,
    });
    Object.defineProperty(HTMLAnchorElement.prototype, "click", {
      value: vi.fn(),
      configurable: true,
    });

    globalThis.fetch = vi.fn((input: RequestInfo | URL) => {
      const url = String(input);
      if (url.includes("/api/dashboard")) {
        return Promise.resolve(new Response(JSON.stringify(dashboardResponse), { status: 200 }));
      }
      if (url.includes("/api/reports/weekly")) {
        return Promise.resolve(new Response(JSON.stringify(reportResponse), { status: 200 }));
      }
      if (url.includes("/api/weigh-ins")) {
        const payload = url.includes(selectedDate) ? [selectedDayWeighIn] : [];
        return Promise.resolve(new Response(JSON.stringify(payload), { status: 200 }));
      }
      if (url.includes("/api/reports/monthly")) {
        return Promise.resolve(new Response(JSON.stringify(monthlyReportResponse), { status: 200 }));
      }
      if (url.includes("/api/export.csv")) {
        return Promise.resolve(new Response("record_type,date\nintake,2026-04-06\n", { status: 200, headers: { "Content-Type": "text/csv" } }));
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

  it("downloads the all-data CSV export", async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(await screen.findByRole("button", { name: "Export all CSV" }));

    await waitFor(() => {
      const fetchMock = globalThis.fetch as unknown as { mock: { calls: Array<[RequestInfo | URL, RequestInit | undefined]> } };
      expect(fetchMock.mock.calls.some(([url]) => String(url).includes("/api/export.csv"))).toBe(true);
      expect(URL.createObjectURL).toHaveBeenCalled();
    });
  });

  it("renders the monthly trends section from the API", async () => {
    render(<App />);

    expect(await screen.findByText("Long-range energy balance")).toBeInTheDocument();
    expect(await screen.findByRole("img", { name: "Monthly energy and weight trends" })).toBeInTheDocument();
    expect(await screen.findByText("Intake vs previous")).toBeInTheDocument();
    expect(await screen.findByText("2026-04-01 to 2026-04-30")).toBeInTheDocument();
  });

  it("renders a responsive trend chart without a forced horizontal scroll width", async () => {
    render(<App />);

    const chart = await screen.findByRole("img", { name: "Expected weight versus actual weight" });
    expect(chart).toHaveClass("w-full");
    expect(chart).not.toHaveClass("min-w-[620px]");
    expect(chart.parentElement).not.toHaveClass("overflow-x-auto");
  });

  it("enables edit mode for intake and weigh-in cards", async () => {
    const user = userEvent.setup();
    render(<App />);

    expect(await screen.findByRole("button", { name: "Edit intake" })).toBeInTheDocument();
    expect(await screen.findByRole("button", { name: "Edit weigh-in" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Edit intake" }));
    expect(screen.getByRole("button", { name: "Save changes" })).toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: "Cancel" }).length).toBeGreaterThan(0);

    await user.click(screen.getByRole("button", { name: "Edit weigh-in" }));
    expect(screen.getAllByRole("button", { name: "Save changes" }).length).toBeGreaterThan(0);
  });

  it("moves to a historical date with the day navigation controls", async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(screen.getByText("Yesterday"));
    expect((await screen.findAllByDisplayValue(yesterday)).length).toBeGreaterThan(0);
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
      if (url.includes("/api/reports/monthly")) {
        return Promise.resolve(new Response(JSON.stringify(monthlyReportResponse), { status: 200 }));
      }
      if (url.includes("/api/weigh-ins")) {
        const payload = url.includes(selectedDate) ? [selectedDayWeighIn] : [];
        return Promise.resolve(new Response(JSON.stringify(payload), { status: 200 }));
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

  it("requests a six-month monthly report when the range toggle changes", async () => {
    const user = userEvent.setup();
    render(<App />);

    await screen.findByText("Long-range energy balance");
    await user.click(screen.getByRole("button", { name: "Last 6 months" }));

    await waitFor(() => {
      const fetchMock = globalThis.fetch as unknown as { mock: { calls: Array<[RequestInfo | URL, RequestInit | undefined]> } };
      const monthlyUrls = fetchMock.mock.calls
        .map(([url]) => String(url))
        .filter((url) => url.includes("/api/reports/monthly"));

      expect(monthlyUrls.some((url) => url.includes("months=6"))).toBe(true);
    });
  });
});
