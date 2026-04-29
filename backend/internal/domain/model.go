package domain

import "time"

const (
	DateLayout         = "2006-01-02"
	MonthLayout        = "2006-01"
	KcalPerKilogram    = 7700.0
	DefaultTrendWindow = 14
)

type Sex string

const (
	SexMale   Sex = "male"
	SexFemale Sex = "female"
)

type BaselineActivity string

const (
	ActivitySedentary        BaselineActivity = "sedentary"
	ActivityLightlyActive    BaselineActivity = "lightly_active"
	ActivityModeratelyActive BaselineActivity = "moderately_active"
	ActivityVeryActive       BaselineActivity = "very_active"
	ActivityExtraActive      BaselineActivity = "extra_active"
)

type ExerciseType string

const (
	ExerciseRunning     ExerciseType = "running"
	ExerciseRoadBike    ExerciseType = "road_biking"
	ExerciseWalking     ExerciseType = "walking"
	ExerciseDailyWalk   ExerciseType = "daily_walking"
	ExerciseKettlebell  ExerciseType = "kettlebell"
	ExerciseOtherCardio ExerciseType = "other_cardio"
)

type Profile struct {
	ID               int64
	Age              int
	Sex              Sex
	HeightCm         int
	CurrentWeightKg  float64
	BaselineActivity BaselineActivity
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type ExerciseEntry struct {
	ID              int64
	Date            time.Time
	ActivityType    ExerciseType
	DurationMinutes int
	DistanceKm      *float64
	StepCount       *int
	Notes           string
	CaloriesBurned  int
	CreatedAt       time.Time
}

type IntakeDay struct {
	Date              time.Time
	BreakfastCalories int
	LunchCalories     int
	DinnerCalories    int
	SnacksCalories    int
	Notes             string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (i IntakeDay) TotalCalories() int {
	return i.BreakfastCalories + i.LunchCalories + i.DinnerCalories + i.SnacksCalories
}

type WeighIn struct {
	ID        int64
	Date      time.Time
	WeightKg  float64
	Notes     string
	CreatedAt time.Time
}

type DailySummary struct {
	Date                time.Time
	IntakeCalories      int
	ExerciseCalories    int
	MaintenanceCalories int
	TotalBurnCalories   int
	DeficitCalories     int
	ExpectedWeightKg    *float64
	ActualWeightKg      *float64
}

type Dashboard struct {
	Date          time.Time
	Profile       *Profile
	Intake        *IntakeDay
	Exercises     []ExerciseEntry
	Summary       DailySummary
	LatestWeighIn *WeighIn
	Trend         []DailySummary
}

type WeeklyReport struct {
	StartDate time.Time
	Days      []DailySummary
}

type MonthlyReportMonth struct {
	Label                      string
	StartDate                  time.Time
	EndDate                    time.Time
	DaysLogged                 int
	WeighInCount               int
	TotalIntakeCalories        int
	TotalExerciseCalories      int
	TotalBurnCalories          int
	NetCalories                int
	AverageDailyIntakeCalories float64
	AverageDailyBurnCalories   float64
	AverageDailyNetCalories    float64
	StartWeightKg              *float64
	EndWeightKg                *float64
	WeightChangeKg             *float64
}

type MonthlyReport struct {
	StartDate  time.Time
	EndDate    time.Time
	Months     []MonthlyReportMonth
	DailyTrend []DailySummary
}

type DataExport struct {
	Profile    *Profile
	IntakeDays []IntakeDay
	Exercises  []ExerciseEntry
	WeighIns   []WeighIn
}

func ParseDate(value string) (time.Time, error) {
	parsed, err := time.Parse(DateLayout, value)
	if err != nil {
		return time.Time{}, err
	}
	return NormalizeDate(parsed), nil
}

func NormalizeDate(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func NormalizeMonthStart(value time.Time) time.Time {
	value = NormalizeDate(value)
	return time.Date(value.Year(), value.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func EndOfMonth(value time.Time) time.Time {
	start := NormalizeMonthStart(value)
	return start.AddDate(0, 1, -1)
}

func FormatDate(value time.Time) string {
	return NormalizeDate(value).Format(DateLayout)
}

func FormatMonth(value time.Time) string {
	return NormalizeMonthStart(value).Format(MonthLayout)
}
