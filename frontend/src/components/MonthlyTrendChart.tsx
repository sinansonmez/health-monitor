import { useEffect, useRef, useState } from "react";

type Point = {
  date: string;
  expected: number | null;
  actual: number | null;
  netCalories: number;
  isMonthStart: boolean;
};

type MonthlyTrendChartProps = {
  points: Point[];
};

const HEIGHT = 288;
const PADDING_X = 40;
const WEIGHT_TOP = 20;
const WEIGHT_BOTTOM = 166;
const BAR_TOP = 190;
const BAR_BOTTOM = 248;
const LABEL_Y = 278;
const MIN_CHART_WIDTH = 360;
const CURVE_SMOOTHING = 1.1;

type ChartCoordinate = {
  x: number;
  y: number;
};

function formatCoordinate(value: number) {
  return value.toFixed(1);
}

function buildSmoothSegment(segment: ChartCoordinate[]) {
  if (segment.length === 0) {
    return "";
  }

  const [firstPoint] = segment;
  if (!firstPoint) {
    return "";
  }

  const commands = [`M ${formatCoordinate(firstPoint.x)} ${formatCoordinate(firstPoint.y)}`];

  for (let index = 0; index < segment.length - 1; index += 1) {
    const previous = segment[index - 1] ?? segment[index];
    const current = segment[index];
    const next = segment[index + 1];

    if (!previous || !current || !next) {
      continue;
    }

    const following = segment[index + 2] ?? next;
    const controlPoint1X = current.x + (((next.x - previous.x) / 6) * CURVE_SMOOTHING);
    const controlPoint1Y = current.y + (((next.y - previous.y) / 6) * CURVE_SMOOTHING);
    const controlPoint2X = next.x - (((following.x - current.x) / 6) * CURVE_SMOOTHING);
    const controlPoint2Y = next.y - (((following.y - current.y) / 6) * CURVE_SMOOTHING);

    commands.push(
      `C ${formatCoordinate(controlPoint1X)} ${formatCoordinate(controlPoint1Y)} ${formatCoordinate(controlPoint2X)} ${formatCoordinate(controlPoint2Y)} ${formatCoordinate(next.x)} ${formatCoordinate(next.y)}`,
    );
  }

  return commands.join(" ");
}

function buildPath(points: Point[], selector: "expected" | "actual", x: (index: number) => number, y: (value: number) => number) {
  const segments: ChartCoordinate[][] = [];
  let currentSegment: ChartCoordinate[] = [];

  points.forEach((point, index) => {
    const value = point[selector];
    if (value === null) {
      if (currentSegment.length > 0) {
        segments.push(currentSegment);
        currentSegment = [];
      }
      return;
    }

    currentSegment.push({ x: x(index), y: y(value) });
  });

  if (currentSegment.length > 0) {
    segments.push(currentSegment);
  }

  return segments.map((segment) => buildSmoothSegment(segment)).filter(Boolean).join(" ");
}

export function MonthlyTrendChart({ points }: MonthlyTrendChartProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [chartWidth, setChartWidth] = useState(MIN_CHART_WIDTH);

  useEffect(() => {
    const container = containerRef.current;
    if (!container) {
      return undefined;
    }

    const syncWidth = (width: number) => {
      setChartWidth(Math.max(MIN_CHART_WIDTH, Math.round(width) || MIN_CHART_WIDTH));
    };

    syncWidth(container.clientWidth);

    if (typeof ResizeObserver === "undefined") {
      return undefined;
    }

    const observer = new ResizeObserver((entries) => {
      const [entry] = entries;
      if (entry) {
        syncWidth(entry.contentRect.width);
      }
    });

    observer.observe(container);
    return () => observer.disconnect();
  }, []);

  if (points.length === 0) {
    return (
      <div className="flex h-72 items-center justify-center rounded-[24px] border border-dashed border-[color:var(--line)] text-sm text-[color:var(--muted)]">
        Log a few weeks of activity and weigh-ins to unlock monthly trends.
      </div>
    );
  }

  const weightValues = points.flatMap((point) => [point.expected, point.actual]).filter((value): value is number => value !== null);
  const hasWeightValues = weightValues.length > 0;
  const minWeight = hasWeightValues ? Math.min(...weightValues) : 0;
  const maxWeight = hasWeightValues ? Math.max(...weightValues) : 1;
  const weightRange = maxWeight - minWeight || 1;
  const maxNetMagnitude = Math.max(...points.map((point) => Math.abs(point.netCalories)), 1);
  const zeroBarY = BAR_TOP + (BAR_BOTTOM - BAR_TOP) / 2;
  const barHalfHeight = (BAR_BOTTOM - BAR_TOP) / 2 - 5;
  const barWidth = Math.max(2, ((chartWidth - PADDING_X * 2) / Math.max(points.length, 1)) * 0.58);
  const labelIndexes = new Set<number>();
  const lastIndex = points.length - 1;

  points.forEach((point, index) => {
    if (index === 0 || index === lastIndex || point.isMonthStart) {
      labelIndexes.add(index);
    }
  });

  const x = (index: number) =>
    points.length === 1 ? chartWidth / 2 : PADDING_X + (index / (points.length - 1)) * (chartWidth - PADDING_X * 2);
  const weightY = (value: number) => WEIGHT_BOTTOM - ((value - minWeight) / weightRange) * (WEIGHT_BOTTOM - WEIGHT_TOP);
  const formatWeightValue = (value: number) => `${value.toFixed(1)} kg`;
  const formatNetValue = (value: number) => `${value > 0 ? "+" : ""}${Math.round(value).toLocaleString()} kcal`;

  return (
    <div ref={containerRef} className="min-w-0">
      <svg viewBox={`0 0 ${chartWidth} ${HEIGHT}`} className="h-72 w-full" role="img" aria-label="Monthly energy and weight trends">
        {hasWeightValues
          ? [0, 1, 2, 3].map((line) => {
              const position = WEIGHT_TOP + (line / 3) * (WEIGHT_BOTTOM - WEIGHT_TOP);
              const tickValue = maxWeight - (line / 3) * weightRange;

              return (
                <g key={`weight-grid-${line}`}>
                  <line
                    x1={PADDING_X}
                    y1={position}
                    x2={chartWidth - PADDING_X}
                    y2={position}
                    stroke="rgba(73,67,54,0.1)"
                    strokeWidth="1"
                  />
                  <text x={PADDING_X - 8} y={position + 4} textAnchor="end" className="fill-[color:var(--muted)] text-[10px]">
                    {tickValue.toFixed(1)}
                  </text>
                </g>
              );
            })
          : null}

        <line x1={PADDING_X} y1={zeroBarY} x2={chartWidth - PADDING_X} y2={zeroBarY} stroke="rgba(73,67,54,0.14)" strokeWidth="1" />
        <text x={chartWidth - PADDING_X + 8} y={BAR_TOP + 6} className="fill-[color:var(--muted)] text-[10px]">
          {formatNetValue(maxNetMagnitude)}
        </text>
        <text x={chartWidth - PADDING_X + 8} y={BAR_BOTTOM} className="fill-[color:var(--muted)] text-[10px]">
          {formatNetValue(-maxNetMagnitude)}
        </text>

        {points.map((point, index) => (
          <g key={`${point.date}-guides`}>
            {point.isMonthStart && index !== 0 ? (
              <line
                x1={x(index)}
                y1={WEIGHT_TOP}
                x2={x(index)}
                y2={BAR_BOTTOM}
                stroke="rgba(73,67,54,0.08)"
                strokeDasharray="3 6"
              />
            ) : null}
            <rect
              x={x(index) - barWidth / 2}
              y={point.netCalories >= 0 ? zeroBarY - (Math.abs(point.netCalories) / maxNetMagnitude) * barHalfHeight : zeroBarY}
              width={barWidth}
              height={(Math.abs(point.netCalories) / maxNetMagnitude) * barHalfHeight}
              rx="3"
              fill={point.netCalories >= 0 ? "rgba(212,106,58,0.26)" : "rgba(15,118,110,0.22)"}
            />
          </g>
        ))}

        {hasWeightValues ? (
          <>
            <path d={buildPath(points, "expected", x, weightY)} fill="none" stroke="var(--accent)" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
            <path d={buildPath(points, "actual", x, weightY)} fill="none" stroke="var(--teal)" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
          </>
        ) : null}

        {points.map((point, index) => (
          <g key={point.date}>
            {point.actual !== null ? <circle cx={x(index)} cy={weightY(point.actual)} r="3.6" fill="var(--teal)" /> : null}
            {labelIndexes.has(index) ? (
              <text x={x(index)} y={LABEL_Y} textAnchor="middle" className="fill-[color:var(--muted)] text-[11px]">
                {new Date(`${point.date}T00:00:00`).toLocaleDateString(undefined, { month: "short" })}
              </text>
            ) : null}
          </g>
        ))}
      </svg>

      <div className="mt-3 flex flex-wrap gap-4 text-sm text-[color:var(--muted)]">
        <div className="flex items-center gap-2">
          <span className="h-2.5 w-2.5 rounded-full bg-[color:var(--accent)]" />
          Expected weight
        </div>
        <div className="flex items-center gap-2">
          <span className="h-2.5 w-2.5 rounded-full bg-[color:var(--teal)]" />
          Actual weight
        </div>
        <div className="flex items-center gap-2">
          <span className="h-2.5 w-5 rounded-full bg-[rgba(212,106,58,0.26)]" />
          Daily net calories
        </div>
      </div>

      {hasWeightValues ? (
        <div className="mt-2 flex flex-wrap gap-6 text-xs text-[color:var(--muted)]">
          <span>Weight range: {formatWeightValue(minWeight)} to {formatWeightValue(maxWeight)}</span>
          <span>Daily net bars use intake minus burn for logged days.</span>
        </div>
      ) : null}
    </div>
  );
}
