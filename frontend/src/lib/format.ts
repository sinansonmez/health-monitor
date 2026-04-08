function toLocalInputValue(date: Date) {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function fromInputValue(value: string) {
  const [year, month, day] = value.split("-").map(Number);
  return new Date(year, month - 1, day);
}

export function todayString() {
  return toLocalInputValue(new Date());
}

export function shiftDate(value: string, offsetDays: number) {
  const date = fromInputValue(value);
  date.setDate(date.getDate() + offsetDays);
  return toLocalInputValue(date);
}

export function formatCalories(value: number | null | undefined) {
  if (value === null || value === undefined) {
    return "--";
  }
  return `${Math.round(value).toLocaleString()} kcal`;
}

export function formatCalorieStatus(value: number | null | undefined) {
  if (value === null || value === undefined) {
    return "--";
  }
  const rounded = Math.round(value);
  const calories = `${Math.abs(rounded).toLocaleString()} kcal`;

  if (rounded > 0) {
    return `Deficit ${calories}`;
  }

  if (rounded < 0) {
    return `Surplus ${calories}`;
  }

  return "0 kcal";
}

export function formatWeight(value: number | null | undefined) {
  if (value === null || value === undefined) {
    return "--";
  }
  return `${value.toFixed(1)} kg`;
}

export function shortDate(value: string) {
  return fromInputValue(value).toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
  });
}

export function formatMonthYear(value: string) {
  return fromInputValue(value).toLocaleDateString(undefined, {
    month: "short",
    year: "numeric",
  });
}

export function formatLongMonthYear(value: string) {
  return fromInputValue(value).toLocaleDateString(undefined, {
    month: "long",
    year: "numeric",
  });
}
