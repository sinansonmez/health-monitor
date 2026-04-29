package service

import (
	"context"
	"testing"
	"time"

	"health-monitor/backend/internal/domain"
)

func TestEstimateBMR(t *testing.T) {
	profile := domain.Profile{
		Age:              34,
		Sex:              domain.SexMale,
		HeightCm:         180,
		CurrentWeightKg:  78,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	got := EstimateBMR(profile)
	if got < 1700 || got > 1800 {
		t.Fatalf("EstimateBMR() = %.2f, want within expected range", got)
	}
}

func TestEstimateExerciseCaloriesRunning(t *testing.T) {
	distance := 4.0
	calories, err := EstimateExerciseCalories(domain.ExerciseRunning, 78, 40, &distance)
	if err != nil {
		t.Fatalf("EstimateExerciseCalories() error = %v", err)
	}
	if calories != 453 {
		t.Fatalf("EstimateExerciseCalories() = %d, want 453", calories)
	}
}

func TestEstimateExerciseCaloriesRoadBike(t *testing.T) {
	distance := 80.0
	calories, err := EstimateExerciseCalories(domain.ExerciseRoadBike, 78, 180, &distance)
	if err != nil {
		t.Fatalf("EstimateExerciseCalories() error = %v", err)
	}
	if calories != 2948 {
		t.Fatalf("EstimateExerciseCalories() = %d, want 2948", calories)
	}
}

func TestPrepareExerciseForLoggingDailyWalking(t *testing.T) {
	profile := domain.Profile{
		Age:              34,
		Sex:              domain.SexMale,
		HeightCm:         180,
		CurrentWeightKg:  78,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	exercise, err := prepareExerciseForLogging(profile, domain.ExerciseEntry{
		ActivityType: domain.ExerciseDailyWalk,
		StepCount:    intPointer(6000),
	})
	if err != nil {
		t.Fatalf("prepareExerciseForLogging() error = %v", err)
	}
	if exercise.DurationMinutes != 60 {
		t.Fatalf("prepareExerciseForLogging() duration = %d, want 60", exercise.DurationMinutes)
	}
	if exercise.DistanceKm == nil {
		t.Fatal("prepareExerciseForLogging() distance = nil, want value")
	}
	if mathAbs(*exercise.DistanceKm-4.482) > 0.001 {
		t.Fatalf("prepareExerciseForLogging() distance = %.3f, want 4.482", *exercise.DistanceKm)
	}

	calories, err := EstimateExerciseCalories(exercise.ActivityType, profile.CurrentWeightKg, exercise.DurationMinutes, exercise.DistanceKm)
	if err != nil {
		t.Fatalf("EstimateExerciseCalories() error = %v", err)
	}
	if calories != 287 {
		t.Fatalf("EstimateExerciseCalories() = %d, want 287", calories)
	}
}

func TestEstimateExerciseCaloriesKettlebell(t *testing.T) {
	calories, err := EstimateExerciseCalories(domain.ExerciseKettlebell, 78, 30, nil)
	if err != nil {
		t.Fatalf("EstimateExerciseCalories() error = %v", err)
	}
	if calories != 328 {
		t.Fatalf("EstimateExerciseCalories() = %d, want 328", calories)
	}
}

func TestEstimateMaintenanceCalories(t *testing.T) {
	profile := domain.Profile{
		Age:              34,
		Sex:              domain.SexMale,
		HeightCm:         180,
		CurrentWeightKg:  78,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	got := EstimateMaintenanceCalories(profile)
	if got != 2697 {
		t.Fatalf("EstimateMaintenanceCalories() = %d, want 2697", got)
	}
}

func TestApplyExpectedWeights(t *testing.T) {
	summaries := []domain.DailySummary{
		{DeficitCalories: 500},
		{DeficitCalories: 700},
		{DeficitCalories: -200},
	}

	applyExpectedWeights(summaries, 0, 80)

	if summaries[0].ExpectedWeightKg == nil || *summaries[0].ExpectedWeightKg != 80 {
		t.Fatalf("day 1 expected weight = %v, want 80", summaries[0].ExpectedWeightKg)
	}

	wantDay2 := 80 - 500.0/domain.KcalPerKilogram
	if summaries[1].ExpectedWeightKg == nil || *summaries[1].ExpectedWeightKg != wantDay2 {
		t.Fatalf("day 2 expected weight = %v, want %f", summaries[1].ExpectedWeightKg, wantDay2)
	}
}

func TestApplyExpectedWeightsDoesNotResetOnLaterWeighIns(t *testing.T) {
	summaries := []domain.DailySummary{
		{DeficitCalories: 500, ActualWeightKg: floatPointer(80)},
		{DeficitCalories: 700, ActualWeightKg: floatPointer(79.8)},
		{DeficitCalories: -200},
	}

	applyExpectedWeights(summaries, 0, 80)

	wantDay2 := 80 - 500.0/domain.KcalPerKilogram
	if summaries[1].ExpectedWeightKg == nil || *summaries[1].ExpectedWeightKg != wantDay2 {
		t.Fatalf("day 2 expected weight = %v, want %f", summaries[1].ExpectedWeightKg, wantDay2)
	}

	wantDay3 := wantDay2 - 700.0/domain.KcalPerKilogram
	if summaries[2].ExpectedWeightKg == nil || *summaries[2].ExpectedWeightKg != wantDay3 {
		t.Fatalf("day 3 expected weight = %v, want %f", summaries[2].ExpectedWeightKg, wantDay3)
	}
}

func TestSummaryForDayWithoutIntakeDoesNotCreateDeficit(t *testing.T) {
	service := &HealthService{}
	profile := &domain.Profile{
		Age:              35,
		Sex:              domain.SexMale,
		HeightCm:         170,
		CurrentWeightKg:  64.8,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	summary := service.summaryForDay(date(2026, time.April, 6), profile, nil, nil, nil)

	if summary.DeficitCalories != 0 {
		t.Fatalf("summary.DeficitCalories = %d, want 0", summary.DeficitCalories)
	}
	if summary.TotalBurnCalories == 0 {
		t.Fatalf("summary.TotalBurnCalories = %d, want non-zero maintenance burn", summary.TotalBurnCalories)
	}
}

func TestSummaryRangeStartsExpectedWeightAtFirstWeighInInWindow(t *testing.T) {
	profile := &domain.Profile{
		Age:              35,
		Sex:              domain.SexMale,
		HeightCm:         170,
		CurrentWeightKg:  64.8,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	store := stubStore{
		weighIns: []domain.WeighIn{
			{Date: date(2026, time.April, 6), WeightKg: 64.8},
		},
	}

	service := NewHealthService(store)
	summaries, err := service.summaryRange(context.Background(), profile, date(2026, time.April, 4), date(2026, time.April, 6))
	if err != nil {
		t.Fatalf("summaryRange() error = %v", err)
	}

	if len(summaries) != 3 {
		t.Fatalf("len(summaries) = %d, want 3", len(summaries))
	}
	if summaries[0].ExpectedWeightKg != nil || summaries[1].ExpectedWeightKg != nil {
		t.Fatalf("expected weights before first weigh-in should be nil: %+v", summaries)
	}
	if summaries[2].ExpectedWeightKg == nil || *summaries[2].ExpectedWeightKg != 64.8 {
		t.Fatalf("day 3 expected weight = %v, want 64.8", summaries[2].ExpectedWeightKg)
	}
	if summaries[0].DeficitCalories != 0 || summaries[1].DeficitCalories != 0 {
		t.Fatalf("blank days should not create deficits: got %d and %d", summaries[0].DeficitCalories, summaries[1].DeficitCalories)
	}
}

func TestSummaryRangeStartsExpectedWeightOnEndDateFromProfileWhenNoWeighInsExist(t *testing.T) {
	profile := &domain.Profile{
		Age:              35,
		Sex:              domain.SexMale,
		HeightCm:         170,
		CurrentWeightKg:  64.8,
		BaselineActivity: domain.ActivityModeratelyActive,
	}

	service := NewHealthService(stubStore{})
	summaries, err := service.summaryRange(context.Background(), profile, date(2026, time.April, 4), date(2026, time.April, 6))
	if err != nil {
		t.Fatalf("summaryRange() error = %v", err)
	}

	if summaries[0].ExpectedWeightKg != nil || summaries[1].ExpectedWeightKg != nil {
		t.Fatalf("expected weights before end date should be nil: %+v", summaries)
	}
	if summaries[2].ExpectedWeightKg == nil || *summaries[2].ExpectedWeightKg != 64.8 {
		t.Fatalf("end-date expected weight = %v, want 64.8", summaries[2].ExpectedWeightKg)
	}
}

func TestValidateExerciseDailyWalkingRequiresSteps(t *testing.T) {
	err := validateExercise(domain.ExerciseEntry{
		ActivityType:    domain.ExerciseDailyWalk,
		DurationMinutes: 60,
	})
	if err == nil {
		t.Fatal("validateExercise() error = nil, want validation error")
	}
	if err.Error() != "daily walking requires a step count" {
		t.Fatalf("validateExercise() error = %q, want daily walking requires a step count", err.Error())
	}
}

func TestDeleteExercise(t *testing.T) {
	var deletedID int64
	service := NewHealthService(stubStore{
		deleteExerciseFn: func(_ context.Context, id int64) (bool, error) {
			deletedID = id
			return true, nil
		},
	})

	if err := service.DeleteExercise(context.Background(), 42); err != nil {
		t.Fatalf("DeleteExercise() error = %v, want nil", err)
	}
	if deletedID != 42 {
		t.Fatalf("DeleteExercise() id = %d, want 42", deletedID)
	}
}

func TestUpdateExerciseRecalculatesCalories(t *testing.T) {
	var updatedExercise domain.ExerciseEntry
	service := NewHealthService(stubStore{
		profile: &domain.Profile{
			Age:              34,
			Sex:              domain.SexMale,
			HeightCm:         180,
			CurrentWeightKg:  78,
			BaselineActivity: domain.ActivityModeratelyActive,
		},
		updateExerciseFn: func(_ context.Context, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
			updatedExercise = exercise
			exercise.CreatedAt = time.Date(2026, time.April, 6, 7, 10, 0, 0, time.UTC)
			return &exercise, nil
		},
	})

	distance := 5.6
	saved, err := service.UpdateExercise(context.Background(), 7, domain.ExerciseEntry{
		Date:            date(2026, time.April, 6),
		ActivityType:    domain.ExerciseRunning,
		DurationMinutes: 32,
		DistanceKm:      &distance,
		Notes:           "Tempo run",
	})
	if err != nil {
		t.Fatalf("UpdateExercise() error = %v", err)
	}
	if updatedExercise.ID != 7 {
		t.Fatalf("UpdateExercise() id = %d, want 7", updatedExercise.ID)
	}
	if updatedExercise.CaloriesBurned != 459 {
		t.Fatalf("UpdateExercise() calories = %d, want 459", updatedExercise.CaloriesBurned)
	}
	if saved == nil || saved.CreatedAt.IsZero() {
		t.Fatalf("UpdateExercise() saved = %+v, want timestamped result", saved)
	}
}

func TestDeleteExerciseMissingEntry(t *testing.T) {
	service := NewHealthService(stubStore{
		deleteExerciseFn: func(context.Context, int64) (bool, error) {
			return false, nil
		},
	})

	err := service.DeleteExercise(context.Background(), 99)
	if err == nil {
		t.Fatal("DeleteExercise() error = nil, want not found error")
	}
	if !IsNotFoundError(err) {
		t.Fatalf("DeleteExercise() error = %v, want not found error", err)
	}
}

func TestDeleteExerciseRejectsInvalidID(t *testing.T) {
	service := NewHealthService(stubStore{})

	err := service.DeleteExercise(context.Background(), 0)
	if err == nil {
		t.Fatal("DeleteExercise() error = nil, want validation error")
	}
	if !IsValidationError(err) {
		t.Fatalf("DeleteExercise() error = %v, want validation error", err)
	}
}

func TestMonthlyReportAggregatesBucketsAcrossRecentMonths(t *testing.T) {
	today := domain.NormalizeDate(time.Now())
	currentMonthStart := domain.NormalizeMonthStart(today)
	previousMonthStart := currentMonthStart.AddDate(0, -1, 0)
	twoMonthsAgoStart := currentMonthStart.AddDate(0, -2, 0)

	service := NewHealthService(stubStore{
		intakeDays: []domain.IntakeDay{
			{Date: twoMonthsAgoStart.AddDate(0, 0, 1), BreakfastCalories: 400, LunchCalories: 600},
			{Date: previousMonthStart.AddDate(0, 0, 5), BreakfastCalories: 500},
			{Date: currentMonthStart, BreakfastCalories: 300},
		},
		exercises: []domain.ExerciseEntry{
			{Date: twoMonthsAgoStart.AddDate(0, 0, 1), CaloriesBurned: 200},
			{Date: previousMonthStart.AddDate(0, 0, 5), CaloriesBurned: 150},
			{Date: currentMonthStart, CaloriesBurned: 100},
		},
		weighIns: []domain.WeighIn{
			{Date: twoMonthsAgoStart.AddDate(0, 0, 2), WeightKg: 81.2},
			{Date: previousMonthStart.AddDate(0, 0, 1), WeightKg: 80.8},
			{Date: previousMonthStart.AddDate(0, 0, 20), WeightKg: 80.1},
			{Date: currentMonthStart, WeightKg: 79.9},
		},
	})

	report, err := service.MonthlyReport(context.Background(), today, 3)
	if err != nil {
		t.Fatalf("MonthlyReport() error = %v", err)
	}

	if got, want := report.StartDate, twoMonthsAgoStart; !got.Equal(want) {
		t.Fatalf("report.StartDate = %v, want %v", got, want)
	}
	if got, want := report.EndDate, today; !got.Equal(want) {
		t.Fatalf("report.EndDate = %v, want %v", got, want)
	}
	if got, want := len(report.Months), 3; got != want {
		t.Fatalf("len(report.Months) = %d, want %d", got, want)
	}
	if got, want := len(report.DailyTrend), int(today.Sub(twoMonthsAgoStart).Hours()/24)+1; got != want {
		t.Fatalf("len(report.DailyTrend) = %d, want %d", got, want)
	}

	firstMonth := report.Months[0]
	if got, want := firstMonth.Label, domain.FormatMonth(twoMonthsAgoStart); got != want {
		t.Fatalf("firstMonth.Label = %q, want %q", got, want)
	}
	if got, want := firstMonth.DaysLogged, 1; got != want {
		t.Fatalf("firstMonth.DaysLogged = %d, want %d", got, want)
	}
	if got, want := firstMonth.TotalIntakeCalories, 1000; got != want {
		t.Fatalf("firstMonth.TotalIntakeCalories = %d, want %d", got, want)
	}
	if got, want := firstMonth.TotalExerciseCalories, 200; got != want {
		t.Fatalf("firstMonth.TotalExerciseCalories = %d, want %d", got, want)
	}
	if got, want := firstMonth.TotalBurnCalories, 200; got != want {
		t.Fatalf("firstMonth.TotalBurnCalories = %d, want %d", got, want)
	}
	if got, want := firstMonth.NetCalories, 800; got != want {
		t.Fatalf("firstMonth.NetCalories = %d, want %d", got, want)
	}
	if got, want := firstMonth.WeighInCount, 1; got != want {
		t.Fatalf("firstMonth.WeighInCount = %d, want %d", got, want)
	}
	if firstMonth.StartWeightKg == nil || *firstMonth.StartWeightKg != 81.2 {
		t.Fatalf("firstMonth.StartWeightKg = %v, want 81.2", firstMonth.StartWeightKg)
	}
	if firstMonth.EndWeightKg == nil || *firstMonth.EndWeightKg != 81.2 {
		t.Fatalf("firstMonth.EndWeightKg = %v, want 81.2", firstMonth.EndWeightKg)
	}
	if firstMonth.WeightChangeKg == nil || *firstMonth.WeightChangeKg != 0 {
		t.Fatalf("firstMonth.WeightChangeKg = %v, want 0", firstMonth.WeightChangeKg)
	}

	secondMonth := report.Months[1]
	if got, want := secondMonth.DaysLogged, 1; got != want {
		t.Fatalf("secondMonth.DaysLogged = %d, want %d", got, want)
	}
	if got, want := secondMonth.WeighInCount, 2; got != want {
		t.Fatalf("secondMonth.WeighInCount = %d, want %d", got, want)
	}
	if secondMonth.StartWeightKg == nil || *secondMonth.StartWeightKg != 80.8 {
		t.Fatalf("secondMonth.StartWeightKg = %v, want 80.8", secondMonth.StartWeightKg)
	}
	if secondMonth.EndWeightKg == nil || *secondMonth.EndWeightKg != 80.1 {
		t.Fatalf("secondMonth.EndWeightKg = %v, want 80.1", secondMonth.EndWeightKg)
	}
	if secondMonth.WeightChangeKg == nil || mathAbs(*secondMonth.WeightChangeKg-(-0.7)) > 0.001 {
		t.Fatalf("secondMonth.WeightChangeKg = %v, want -0.7", secondMonth.WeightChangeKg)
	}

	currentMonth := report.Months[2]
	if got, want := currentMonth.EndDate, today; !got.Equal(want) {
		t.Fatalf("currentMonth.EndDate = %v, want %v", got, want)
	}
	if got, want := currentMonth.TotalIntakeCalories, 300; got != want {
		t.Fatalf("currentMonth.TotalIntakeCalories = %d, want %d", got, want)
	}
	if got, want := currentMonth.TotalExerciseCalories, 100; got != want {
		t.Fatalf("currentMonth.TotalExerciseCalories = %d, want %d", got, want)
	}
	if got, want := currentMonth.NetCalories, 200; got != want {
		t.Fatalf("currentMonth.NetCalories = %d, want %d", got, want)
	}
	if currentMonth.AverageDailyNetCalories != float64(currentMonth.NetCalories)/float64(int(today.Sub(currentMonthStart).Hours()/24)+1) {
		t.Fatalf("currentMonth.AverageDailyNetCalories = %f, want bucket average", currentMonth.AverageDailyNetCalories)
	}
}

func TestMonthlyReportLeavesEmptyMonthWeightsNil(t *testing.T) {
	service := NewHealthService(stubStore{})

	report, err := service.MonthlyReport(context.Background(), date(2026, time.April, 18), 3)
	if err != nil {
		t.Fatalf("MonthlyReport() error = %v", err)
	}

	for _, month := range report.Months {
		if month.TotalIntakeCalories != 0 || month.TotalExerciseCalories != 0 || month.TotalBurnCalories != 0 || month.NetCalories != 0 {
			t.Fatalf("month %+v should be empty", month)
		}
		if month.StartWeightKg != nil || month.EndWeightKg != nil || month.WeightChangeKg != nil {
			t.Fatalf("month weights should be nil for empty data: %+v", month)
		}
	}
}

func TestMonthlyReportRejectsUnsupportedMonthCount(t *testing.T) {
	service := NewHealthService(stubStore{})

	_, err := service.MonthlyReport(context.Background(), date(2026, time.April, 18), 2)
	if err == nil {
		t.Fatal("MonthlyReport() error = nil, want validation error")
	}
	if !IsValidationError(err) {
		t.Fatalf("MonthlyReport() error = %v, want validation error", err)
	}
}

type stubStore struct {
	profile          *domain.Profile
	intakeDays       []domain.IntakeDay
	exercises        []domain.ExerciseEntry
	weighIns         []domain.WeighIn
	deleteExerciseFn func(context.Context, int64) (bool, error)
	updateExerciseFn func(context.Context, domain.ExerciseEntry) (*domain.ExerciseEntry, error)
}

func (s stubStore) GetProfile(context.Context) (*domain.Profile, error) {
	return s.profile, nil
}

func (s stubStore) UpsertProfile(context.Context, domain.Profile) (*domain.Profile, error) {
	panic("unexpected call to UpsertProfile")
}

func (s stubStore) CreateExercise(context.Context, domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
	panic("unexpected call to CreateExercise")
}

func (s stubStore) UpdateExercise(ctx context.Context, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
	if s.updateExerciseFn != nil {
		return s.updateExerciseFn(ctx, exercise)
	}
	panic("unexpected call to UpdateExercise")
}

func (s stubStore) DeleteExercise(ctx context.Context, id int64) (bool, error) {
	if s.deleteExerciseFn != nil {
		return s.deleteExerciseFn(ctx, id)
	}
	panic("unexpected call to DeleteExercise")
}

func (s stubStore) ListExercises(context.Context, time.Time, time.Time) ([]domain.ExerciseEntry, error) {
	return append([]domain.ExerciseEntry(nil), s.exercises...), nil
}

func (s stubStore) GetIntakeDay(context.Context, time.Time) (*domain.IntakeDay, error) {
	panic("unexpected call to GetIntakeDay")
}

func (s stubStore) UpsertIntakeDay(context.Context, domain.IntakeDay) (*domain.IntakeDay, error) {
	panic("unexpected call to UpsertIntakeDay")
}

func (s stubStore) ListIntakeDays(context.Context, time.Time, time.Time) ([]domain.IntakeDay, error) {
	return append([]domain.IntakeDay(nil), s.intakeDays...), nil
}

func (s stubStore) UpsertWeighIn(context.Context, domain.WeighIn) (*domain.WeighIn, error) {
	panic("unexpected call to UpsertWeighIn")
}

func (s stubStore) ListWeighIns(context.Context, time.Time, time.Time) ([]domain.WeighIn, error) {
	return append([]domain.WeighIn(nil), s.weighIns...), nil
}

func (s stubStore) GetLatestWeighIn(_ context.Context, onOrBefore time.Time) (*domain.WeighIn, error) {
	var latest *domain.WeighIn
	for _, item := range s.weighIns {
		if item.Date.After(onOrBefore) {
			continue
		}
		candidate := item
		latest = &candidate
	}
	return latest, nil
}

func date(year int, month time.Month, day int) time.Time {
	return domain.NormalizeDate(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

func intPointer(value int) *int {
	return &value
}

func floatPointer(value float64) *float64 {
	return &value
}

func mathAbs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}
