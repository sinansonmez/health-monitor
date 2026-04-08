import { useEffect, useRef, useState } from "react";

type Point = {
  label: string;
  expected: number | null;
  actual: number | null;
};

type LineChartProps = {
  points: Point[];
};

const HEIGHT = 240;
const PADDING = 36;
const LABEL_OFFSET = 12;
const MIN_CHART_WIDTH = 320;
const MIN_LABEL_WIDTH = 420;
const CURVE_SMOOTHING = 0.9;

type ChartCoordinate = {
  x: number;
  y: number;
};

function roundWeightValue(value: number | null) {
  return value === null ? null : Number(value.toFixed(1));
}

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

export function LineChart({ points }: LineChartProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [chartWidth, setChartWidth] = useState(MIN_CHART_WIDTH);
  const roundedPoints = points.map((point) => ({
    ...point,
    expected: roundWeightValue(point.expected),
    actual: roundWeightValue(point.actual),
  }));
  const values = roundedPoints.flatMap((point) => [point.expected, point.actual]).filter((value): value is number => value !== null);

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

  if (values.length === 0) {
    return (
      <div className="flex h-60 items-center justify-center rounded-[24px] border border-dashed border-[color:var(--line)] text-sm text-[color:var(--muted)]">
        Add weigh-ins to compare your actual and expected trend.
      </div>
    );
  }

  const min = Math.min(...values);
  const max = Math.max(...values);
  const range = max - min || 1;
  const showPointLabels = chartWidth >= MIN_LABEL_WIDTH;

  const y = (value: number) => HEIGHT - PADDING - ((value - min) / range) * (HEIGHT - PADDING * 2);
  const x = (index: number) =>
    points.length === 1 ? chartWidth / 2 : PADDING + (index / (points.length - 1)) * (chartWidth - PADDING * 2);
  const formatValue = (value: number) => `${value.toFixed(1)} kg`;
  const clampLabelY = (position: number) => Math.min(HEIGHT - 28, Math.max(16, position));

  const buildPath = (selector: "expected" | "actual") => {
    const segments: ChartCoordinate[][] = [];
    let currentSegment: ChartCoordinate[] = [];

    roundedPoints.forEach((point, index) => {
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
  };

  return (
    <div ref={containerRef} className="min-w-0">
      <svg viewBox={`0 0 ${chartWidth} ${HEIGHT}`} className="h-60 w-full" role="img" aria-label="Expected weight versus actual weight">
        {[0, 1, 2, 3].map((line) => {
          const position = PADDING + (line / 3) * (HEIGHT - PADDING * 2);
          const tickValue = max - (line / 3) * range;

          return (
            <g key={line}>
              <line x1={PADDING} y1={position} x2={chartWidth - PADDING} y2={position} stroke="rgba(73,67,54,0.1)" strokeWidth="1" />
              <text x={PADDING - 8} y={position + 4} textAnchor="end" className="fill-[color:var(--muted)] text-[10px]">
                {tickValue.toFixed(1)}
              </text>
            </g>
          );
        })}

        <path d={buildPath("expected")} fill="none" stroke="var(--accent)" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
        <path d={buildPath("actual")} fill="none" stroke="var(--teal)" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />

        {roundedPoints.map((point, index) => (
          <g key={point.label}>
            {point.expected !== null ? (
              <>
                <circle cx={x(index)} cy={y(point.expected)} r="4" fill="var(--accent)" />
                {showPointLabels ? (
                  <text
                    x={x(index)}
                    y={clampLabelY(y(point.expected) - LABEL_OFFSET)}
                    textAnchor="middle"
                    fontSize="10"
                    fontWeight="600"
                    fill="var(--accent)"
                    stroke="rgba(255,255,255,0.95)"
                    strokeWidth="3"
                    paintOrder="stroke"
                  >
                    {formatValue(point.expected)}
                  </text>
                ) : null}
              </>
            ) : null}
            {point.actual !== null ? (
              <>
                <circle cx={x(index)} cy={y(point.actual)} r="4" fill="var(--teal)" />
                {showPointLabels ? (
                  <text
                    x={x(index)}
                    y={clampLabelY(y(point.actual) + LABEL_OFFSET + 2)}
                    textAnchor="middle"
                    fontSize="10"
                    fontWeight="600"
                    fill="var(--teal)"
                    stroke="rgba(255,255,255,0.95)"
                    strokeWidth="3"
                    paintOrder="stroke"
                  >
                    {formatValue(point.actual)}
                  </text>
                ) : null}
              </>
            ) : null}
            <text x={x(index)} y={HEIGHT - 8} textAnchor="middle" className="fill-[color:var(--muted)] text-[11px]">
              {point.label}
            </text>
          </g>
        ))}
      </svg>

      <div className="mt-3 flex gap-4 text-sm text-[color:var(--muted)]">
        <div className="flex items-center gap-2">
          <span className="h-2.5 w-2.5 rounded-full bg-[color:var(--accent)]" />
          Expected
        </div>
        <div className="flex items-center gap-2">
          <span className="h-2.5 w-2.5 rounded-full bg-[color:var(--teal)]" />
          Actual
        </div>
      </div>
    </div>
  );
}
