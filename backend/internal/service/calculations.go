package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"health-monitor/backend/internal/domain"
)

const (
	dailyWalkingCadenceStepsPerMinute = 100.0
	maleStepLengthFactor              = 0.415
	femaleStepLengthFactor            = 0.413
	defaultMonthlyReportMonths        = 3
	extendedMonthlyReportMonths       = 6
)

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}

type NotFoundError struct {
	Message string
}

func (e NotFoundError) Error() string {
	return e.Message
}

func NewValidationError(message string) error {
	return ValidationError{Message: message}
}

func IsValidationError(err error) bool {
	var target ValidationError
	return errors.As(err, &target)
}

func NewNotFoundError(message string) error {
	return NotFoundError{Message: message}
}

func IsNotFoundError(err error) bool {
	var target NotFoundError
	return errors.As(err, &target)
}

type Store interface {
	GetProfile(ctx context.Context) (*domain.Profile, error)
	UpsertProfile(ctx context.Context, profile domain.Profile) (*domain.Profile, error)
	CreateExercise(ctx context.Context, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error)
	UpdateExercise(ctx context.Context, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error)
	DeleteExercise(ctx context.Context, id int64) (bool, error)
	ListExercises(ctx context.Context, start, end time.Time) ([]domain.ExerciseEntry, error)
	GetIntakeDay(ctx context.Context, day time.Time) (*domain.IntakeDay, error)
	UpsertIntakeDay(ctx context.Context, intake domain.IntakeDay) (*domain.IntakeDay, error)
	ListIntakeDays(ctx context.Context, start, end time.Time) ([]domain.IntakeDay, error)
	UpsertWeighIn(ctx context.Context, weighIn domain.WeighIn) (*domain.WeighIn, error)
	ListWeighIns(ctx context.Context, start, end time.Time) ([]domain.WeighIn, error)
	GetLatestWeighIn(ctx context.Context, onOrBefore time.Time) (*domain.WeighIn, error)
}

type HealthService struct {
	store Store
}

func NewHealthService(store Store) *HealthService {
	return &HealthService{store: store}
}

func (s *HealthService) GetProfile(ctx context.Context) (*domain.Profile, error) {
	return s.store.GetProfile(ctx)
}

func (s *HealthService) GetIntakeDay(ctx context.Context, day time.Time) (*domain.IntakeDay, error) {
	return s.store.GetIntakeDay(ctx, domain.NormalizeDate(day))
}

func (s *HealthService) SaveProfile(ctx context.Context, profile domain.Profile) (*domain.Profile, error) {
	if err := validateProfile(profile); err != nil {
		return nil, err
	}
	profile.Sex = domain.Sex(profile.Sex)
	profile.BaselineActivity = domain.BaselineActivity(profile.BaselineActivity)
	return s.store.UpsertProfile(ctx, profile)
}

func (s *HealthService) LogExercise(ctx context.Context, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
	profile, err := s.store.GetProfile(ctx)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, NewValidationError("set up your profile before logging exercise")
	}
	exercise, err = prepareExerciseForLogging(*profile, exercise)
	if err != nil {
		return nil, err
	}
	if err := validateExercise(exercise); err != nil {
		return nil, err
	}

	calories, err := EstimateExerciseCalories(exercise.ActivityType, profile.CurrentWeightKg, exercise.DurationMinutes, exercise.DistanceKm)
	if err != nil {
		return nil, err
	}

	exercise.Date = domain.NormalizeDate(exercise.Date)
	exercise.CaloriesBurned = calories
	return s.store.CreateExercise(ctx, exercise)
}

func (s *HealthService) UpdateExercise(ctx context.Context, id int64, exercise domain.ExerciseEntry) (*domain.ExerciseEntry, error) {
	if id <= 0 {
		return nil, NewValidationError("exercise id must be positive")
	}

	profile, err := s.store.GetProfile(ctx)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, NewValidationError("set up your profile before logging exercise")
	}

	exercise, err = prepareExerciseForLogging(*profile, exercise)
	if err != nil {
		return nil, err
	}
	if err := validateExercise(exercise); err != nil {
		return nil, err
	}

	calories, err := EstimateExerciseCalories(exercise.ActivityType, profile.CurrentWeightKg, exercise.DurationMinutes, exercise.DistanceKm)
	if err != nil {
		return nil, err
	}

	exercise.ID = id
	exercise.Date = domain.NormalizeDate(exercise.Date)
	exercise.CaloriesBurned = calories

	updated, err := s.store.UpdateExercise(ctx, exercise)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, NewNotFoundError("exercise not found")
	}

	return updated, nil
}

func (s *HealthService) DeleteExercise(ctx context.Context, id int64) error {
	if id <= 0 {
		return NewValidationError("exercise id must be positive")
	}

	deleted, err := s.store.DeleteExercise(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return NewNotFoundError("exercise not found")
	}
	return nil
}

func prepareExerciseForLogging(profile domain.Profile, exercise domain.ExerciseEntry) (domain.ExerciseEntry, error) {
	if exercise.ActivityType != domain.ExerciseDailyWalk {
		return exercise, nil
	}
	if exercise.StepCount == nil || *exercise.StepCount <= 0 {
		return exercise, NewValidationError("daily walking requires a step count")
	}

	durationMinutes := int(math.Max(1, math.Round(float64(*exercise.StepCount)/dailyWalkingCadenceStepsPerMinute)))
	distanceKm := estimateDailyWalkingDistanceKm(profile, *exercise.StepCount)

	exercise.DurationMinutes = durationMinutes
	exercise.DistanceKm = &distanceKm
	return exercise, nil
}

func estimateDailyWalkingDistanceKm(profile domain.Profile, stepCount int) float64 {
	stepLengthFactor := maleStepLengthFactor
	if profile.Sex == domain.SexFemale {
		stepLengthFactor = femaleStepLengthFactor
	}

	return float64(stepCount) * float64(profile.HeightCm) * stepLengthFactor / 100000
}

func (s *HealthService) SaveIntakeDay(ctx context.Context, intake domain.IntakeDay) (*domain.IntakeDay, error) {
	if err := validateIntake(intake); err != nil {
		return nil, err
	}
	intake.Date = domain.NormalizeDate(intake.Date)
	return s.store.UpsertIntakeDay(ctx, intake)
}

func (s *HealthService) SaveWeighIn(ctx context.Context, weighIn domain.WeighIn) (*domain.WeighIn, error) {
	if err := validateWeighIn(weighIn); err != nil {
		return nil, err
	}
	weighIn.Date = domain.NormalizeDate(weighIn.Date)

	saved, err := s.store.UpsertWeighIn(ctx, weighIn)
	if err != nil {
		return nil, err
	}

	profile, err := s.store.GetProfile(ctx)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return saved, nil
	}

	latest, err := s.store.GetLatestWeighIn(ctx, time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC))
	if err != nil {
		return nil, err
	}
	if latest != nil {
		profile.CurrentWeightKg = latest.WeightKg
		if _, err := s.store.UpsertProfile(ctx, *profile); err != nil {
			return nil, err
		}
	}

	return saved, nil
}

func (s *HealthService) ListExercises(ctx context.Context, start, end time.Time) ([]domain.ExerciseEntry, error) {
	return s.store.ListExercises(ctx, domain.NormalizeDate(start), domain.NormalizeDate(end))
}

func (s *HealthService) ListWeighIns(ctx context.Context, start, end time.Time) ([]domain.WeighIn, error) {
	return s.store.ListWeighIns(ctx, domain.NormalizeDate(start), domain.NormalizeDate(end))
}

func (s *HealthService) Dashboard(ctx context.Context, date time.Time) (*domain.Dashboard, error) {
	date = domain.NormalizeDate(date)
	profile, err := s.store.GetProfile(ctx)
	if err != nil {
		return nil, err
	}
	intake, err := s.store.GetIntakeDay(ctx, date)
	if err != nil {
		return nil, err
	}
	exercises, err := s.store.ListExercises(ctx, date, date)
	if err != nil {
		return nil, err
	}
	latestWeighIn, err := s.store.GetLatestWeighIn(ctx, date)
	if err != nil {
		return nil, err
	}

	trendStart := date.AddDate(0, 0, -(domain.DefaultTrendWindow - 1))
	trend, err := s.summaryRange(ctx, profile, trendStart, date)
	if err != nil {
		return nil, err
	}

	var summary domain.DailySummary
	if len(trend) > 0 {
		summary = trend[len(trend)-1]
	} else {
		summary = s.summaryForDay(date, profile, intake, exercises, nil)
	}

	return &domain.Dashboard{
		Date:          date,
		Profile:       profile,
		Intake:        intake,
		Exercises:     exercises,
		Summary:       summary,
		LatestWeighIn: latestWeighIn,
		Trend:         trend,
	}, nil
}

func (s *HealthService) WeeklyReport(ctx context.Context, start time.Time) (*domain.WeeklyReport, error) {
	start = domain.NormalizeDate(start)
	end := start.AddDate(0, 0, 6)

	profile, err := s.store.GetProfile(ctx)
	if err != nil {
		return nil, err
	}
	days, err := s.summaryRange(ctx, profile, start, end)
	if err != nil {
		return nil, err
	}
	return &domain.WeeklyReport{StartDate: start, Days: days}, nil
}

func (s *HealthService) MonthlyReport(ctx context.Context, focusDate time.Time, months int) (*domain.MonthlyReport, error) {
	if months != defaultMonthlyReportMonths && months != extendedMonthlyReportMonths {
		return nil, NewValidationError("months must be 3 or 6")
	}

	focusDate = domain.NormalizeDate(focusDate)
	lastMonthStart := domain.NormalizeMonthStart(focusDate)
	start := lastMonthStart.AddDate(0, -(months - 1), 0)
	end := domain.EndOfMonth(lastMonthStart)

	today := domain.NormalizeDate(time.Now())
	if domain.NormalizeMonthStart(today).Equal(lastMonthStart) {
		if today.Before(end) {
			end = today
		}
		if focusDate.Before(end) {
			end = focusDate
		}
	}

	profile, err := s.store.GetProfile(ctx)
	if err != nil {
		return nil, err
	}

	dailyTrend, err := s.summaryRange(ctx, profile, start, end)
	if err != nil {
		return nil, err
	}

	intakeDays, err := s.store.ListIntakeDays(ctx, start, end)
	if err != nil {
		return nil, err
	}
	exercises, err := s.store.ListExercises(ctx, start, end)
	if err != nil {
		return nil, err
	}
	weighIns, err := s.store.ListWeighIns(ctx, start, end)
	if err != nil {
		return nil, err
	}

	return &domain.MonthlyReport{
		StartDate:  start,
		EndDate:    end,
		Months:     buildMonthlyReportMonths(start, months, end, dailyTrend, intakeDays, exercises, weighIns),
		DailyTrend: dailyTrend,
	}, nil
}

func (s *HealthService) ExportData(ctx context.Context) (*domain.DataExport, error) {
	start, end := fullExportDateRange()

	profile, err := s.store.GetProfile(ctx)
	if err != nil {
		return nil, err
	}
	intakeDays, err := s.store.ListIntakeDays(ctx, start, end)
	if err != nil {
		return nil, err
	}
	exercises, err := s.store.ListExercises(ctx, start, end)
	if err != nil {
		return nil, err
	}
	weighIns, err := s.store.ListWeighIns(ctx, start, end)
	if err != nil {
		return nil, err
	}

	return &domain.DataExport{
		Profile:    profile,
		IntakeDays: intakeDays,
		Exercises:  exercises,
		WeighIns:   weighIns,
	}, nil
}

func fullExportDateRange() (time.Time, time.Time) {
	return time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC), time.Date(9999, time.December, 31, 0, 0, 0, 0, time.UTC)
}

func (s *HealthService) summaryRange(ctx context.Context, profile *domain.Profile, start, end time.Time) ([]domain.DailySummary, error) {
	start = domain.NormalizeDate(start)
	end = domain.NormalizeDate(end)
	if end.Before(start) {
		return nil, NewValidationError("start date must be before end date")
	}

	summaries, err := s.rawDailySummaries(ctx, profile, start, end)
	if err != nil {
		return nil, err
	}

	anchorIndex, anchorWeight, err := s.expectedWeightAnchor(ctx, profile, summaries, start)
	if err != nil {
		return nil, err
	}
	if anchorIndex >= 0 {
		applyExpectedWeights(summaries, anchorIndex, anchorWeight)
	}
	return summaries, nil
}

func (s *HealthService) rawDailySummaries(ctx context.Context, profile *domain.Profile, start, end time.Time) ([]domain.DailySummary, error) {
	intakeDays, err := s.store.ListIntakeDays(ctx, start, end)
	if err != nil {
		return nil, err
	}
	exercises, err := s.store.ListExercises(ctx, start, end)
	if err != nil {
		return nil, err
	}
	weighIns, err := s.store.ListWeighIns(ctx, start, end)
	if err != nil {
		return nil, err
	}

	intakeByDate := make(map[string]*domain.IntakeDay, len(intakeDays))
	for i := range intakeDays {
		intakeByDate[domain.FormatDate(intakeDays[i].Date)] = &intakeDays[i]
	}

	exerciseByDate := make(map[string][]domain.ExerciseEntry)
	for _, item := range exercises {
		key := domain.FormatDate(item.Date)
		exerciseByDate[key] = append(exerciseByDate[key], item)
	}

	weighByDate := make(map[string]float64, len(weighIns))
	for _, item := range weighIns {
		weighByDate[domain.FormatDate(item.Date)] = item.WeightKg
	}

	summaries := make([]domain.DailySummary, 0, int(end.Sub(start).Hours()/24)+1)
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		key := domain.FormatDate(day)
		summary := s.summaryForDay(day, profile, intakeByDate[key], exerciseByDate[key], weightPointer(weighByDate, key))
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

func (s *HealthService) summaryForDay(day time.Time, profile *domain.Profile, intake *domain.IntakeDay, exercises []domain.ExerciseEntry, actualWeight *float64) domain.DailySummary {
	intakeCalories := 0
	if intake != nil {
		intakeCalories = intake.TotalCalories()
	}

	exerciseCalories := 0
	for _, item := range exercises {
		exerciseCalories += item.CaloriesBurned
	}

	maintenanceCalories := 0
	totalBurnCalories := exerciseCalories
	if profile != nil {
		maintenanceCalories = EstimateMaintenanceCalories(*profile)
		totalBurnCalories = maintenanceCalories + exerciseCalories
	}

	deficitCalories := 0
	if intake != nil {
		deficitCalories = totalBurnCalories - intakeCalories
	}

	return domain.DailySummary{
		Date:                domain.NormalizeDate(day),
		IntakeCalories:      intakeCalories,
		ExerciseCalories:    exerciseCalories,
		MaintenanceCalories: maintenanceCalories,
		TotalBurnCalories:   totalBurnCalories,
		DeficitCalories:     deficitCalories,
		ActualWeightKg:      actualWeight,
	}
}

func (s *HealthService) expectedWeightAnchor(
	ctx context.Context,
	profile *domain.Profile,
	summaries []domain.DailySummary,
	start time.Time,
) (int, float64, error) {
	latestWeighIn, err := s.store.GetLatestWeighIn(ctx, start)
	if err != nil {
		return -1, 0, err
	}
	if latestWeighIn != nil {
		return 0, latestWeighIn.WeightKg, nil
	}

	for i, summary := range summaries {
		if summary.ActualWeightKg != nil {
			return i, *summary.ActualWeightKg, nil
		}
	}

	if profile != nil && len(summaries) > 0 {
		return len(summaries) - 1, profile.CurrentWeightKg, nil
	}

	return -1, 0, nil
}

func applyExpectedWeights(summaries []domain.DailySummary, anchorIndex int, anchorWeight float64) {
	if anchorIndex < 0 || anchorIndex >= len(summaries) {
		return
	}

	currentExpected := anchorWeight
	for i := anchorIndex; i < len(summaries); i++ {
		expected := currentExpected
		summaries[i].ExpectedWeightKg = &expected
		currentExpected -= float64(summaries[i].DeficitCalories) / domain.KcalPerKilogram
	}
}

func weightPointer(weights map[string]float64, key string) *float64 {
	value, ok := weights[key]
	if !ok {
		return nil
	}
	copied := value
	return &copied
}

func buildMonthlyReportMonths(
	start time.Time,
	months int,
	end time.Time,
	dailyTrend []domain.DailySummary,
	intakeDays []domain.IntakeDay,
	exercises []domain.ExerciseEntry,
	weighIns []domain.WeighIn,
) []domain.MonthlyReportMonth {
	buckets := make([]domain.MonthlyReportMonth, 0, months)
	loggedDays := make([]map[string]struct{}, 0, months)

	for index := 0; index < months; index++ {
		monthStart := start.AddDate(0, index, 0)
		monthEnd := domain.EndOfMonth(monthStart)
		if monthEnd.After(end) {
			monthEnd = end
		}

		buckets = append(buckets, domain.MonthlyReportMonth{
			Label:     domain.FormatMonth(monthStart),
			StartDate: monthStart,
			EndDate:   monthEnd,
		})
		loggedDays = append(loggedDays, make(map[string]struct{}))
	}

	for _, intake := range intakeDays {
		if index := monthIndexFromStart(start, intake.Date); index >= 0 && index < len(loggedDays) {
			loggedDays[index][domain.FormatDate(intake.Date)] = struct{}{}
		}
	}

	for _, exercise := range exercises {
		if index := monthIndexFromStart(start, exercise.Date); index >= 0 && index < len(loggedDays) {
			loggedDays[index][domain.FormatDate(exercise.Date)] = struct{}{}
		}
	}

	for _, summary := range dailyTrend {
		index := monthIndexFromStart(start, summary.Date)
		if index < 0 || index >= len(buckets) {
			continue
		}

		bucket := &buckets[index]
		bucket.TotalIntakeCalories += summary.IntakeCalories
		bucket.TotalExerciseCalories += summary.ExerciseCalories
		bucket.TotalBurnCalories += summary.TotalBurnCalories
		bucket.NetCalories -= summary.DeficitCalories
		if summary.ActualWeightKg != nil {
			bucket.WeighInCount++
			if bucket.StartWeightKg == nil {
				bucket.StartWeightKg = copyFloatPointer(*summary.ActualWeightKg)
			}
			bucket.EndWeightKg = copyFloatPointer(*summary.ActualWeightKg)
		}
	}

	for _, weighIn := range weighIns {
		index := monthIndexFromStart(start, weighIn.Date)
		if index < 0 || index >= len(buckets) {
			continue
		}

		bucket := &buckets[index]
		if bucket.StartWeightKg == nil {
			bucket.StartWeightKg = copyFloatPointer(weighIn.WeightKg)
		}
		bucket.EndWeightKg = copyFloatPointer(weighIn.WeightKg)
	}

	for index := range buckets {
		bucket := &buckets[index]
		bucket.DaysLogged = len(loggedDays[index])

		daysInBucket := int(bucket.EndDate.Sub(bucket.StartDate).Hours()/24) + 1
		if daysInBucket > 0 {
			bucket.AverageDailyIntakeCalories = float64(bucket.TotalIntakeCalories) / float64(daysInBucket)
			bucket.AverageDailyBurnCalories = float64(bucket.TotalBurnCalories) / float64(daysInBucket)
			bucket.AverageDailyNetCalories = float64(bucket.NetCalories) / float64(daysInBucket)
		}

		if bucket.StartWeightKg != nil && bucket.EndWeightKg != nil {
			bucket.WeightChangeKg = copyFloatPointer(*bucket.EndWeightKg - *bucket.StartWeightKg)
		}
	}

	return buckets
}

func monthIndexFromStart(start, value time.Time) int {
	start = domain.NormalizeMonthStart(start)
	value = domain.NormalizeMonthStart(value)
	return (value.Year()-start.Year())*12 + int(value.Month()-start.Month())
}

func copyFloatPointer(value float64) *float64 {
	copied := value
	return &copied
}

func EstimateMaintenanceCalories(profile domain.Profile) int {
	bmr := EstimateBMR(profile)
	return int(math.Round(bmr * activityFactor(profile.BaselineActivity)))
}

func EstimateBMR(profile domain.Profile) float64 {
	if profile.Sex == domain.SexFemale {
		return 10*profile.CurrentWeightKg + 6.25*float64(profile.HeightCm) - 5*float64(profile.Age) - 161
	}
	return 10*profile.CurrentWeightKg + 6.25*float64(profile.HeightCm) - 5*float64(profile.Age) + 5
}

func EstimateExerciseCalories(activityType domain.ExerciseType, weightKg float64, durationMinutes int, distanceKm *float64) (int, error) {
	if weightKg <= 0 {
		return 0, NewValidationError("weight must be greater than zero")
	}
	if durationMinutes <= 0 {
		return 0, NewValidationError("duration must be greater than zero")
	}

	met, err := metForExercise(activityType, durationMinutes, distanceKm)
	if err != nil {
		return 0, err
	}

	calories := met * 3.5 * weightKg / 200 * float64(durationMinutes)
	return int(math.Round(calories)), nil
}

func metForExercise(activityType domain.ExerciseType, durationMinutes int, distanceKm *float64) (float64, error) {
	speedKmh := 0.0
	if distanceKm != nil && durationMinutes > 0 {
		speedKmh = *distanceKm / (float64(durationMinutes) / 60)
	}

	switch activityType {
	case domain.ExerciseRunning:
		switch {
		case speedKmh == 0:
			return 8.3, nil
		case speedKmh < 8:
			return 8.3, nil
		case speedKmh < 9:
			return 9.0, nil
		case speedKmh < 9.8:
			return 9.8, nil
		case speedKmh < 11:
			return 10.5, nil
		case speedKmh < 12:
			return 11.0, nil
		case speedKmh < 13:
			return 11.8, nil
		default:
			return 12.8, nil
		}
	case domain.ExerciseRoadBike:
		switch {
		case speedKmh == 0:
			return 8.0, nil
		case speedKmh < 16:
			return 4.0, nil
		case speedKmh < 19:
			return 6.8, nil
		case speedKmh < 22:
			return 8.0, nil
		case speedKmh < 25:
			return 10.0, nil
		case speedKmh < 30:
			return 12.0, nil
		default:
			return 16.0, nil
		}
	case domain.ExerciseWalking, domain.ExerciseDailyWalk:
		switch {
		case speedKmh == 0:
			return 3.5, nil
		case speedKmh < 3.2:
			return 2.8, nil
		case speedKmh < 4.0:
			return 3.0, nil
		case speedKmh < 5.0:
			return 3.5, nil
		case speedKmh < 5.6:
			return 4.3, nil
		default:
			return 5.0, nil
		}
	case domain.ExerciseKettlebell:
		return 8.0, nil
	case domain.ExerciseOtherCardio:
		return 7.0, nil
	default:
		return 0, NewValidationError(fmt.Sprintf("unsupported activity type %q", activityType))
	}
}

func activityFactor(level domain.BaselineActivity) float64 {
	switch level {
	case domain.ActivitySedentary:
		return 1.2
	case domain.ActivityLightlyActive:
		return 1.375
	case domain.ActivityModeratelyActive:
		return 1.55
	case domain.ActivityVeryActive:
		return 1.725
	case domain.ActivityExtraActive:
		return 1.9
	default:
		return 1.2
	}
}

func validateProfile(profile domain.Profile) error {
	if profile.Age < 10 || profile.Age > 120 {
		return NewValidationError("age must be between 10 and 120")
	}
	if profile.HeightCm < 100 || profile.HeightCm > 250 {
		return NewValidationError("height must be between 100 cm and 250 cm")
	}
	if profile.CurrentWeightKg < 20 || profile.CurrentWeightKg > 400 {
		return NewValidationError("weight must be between 20 kg and 400 kg")
	}
	if profile.Sex != domain.SexMale && profile.Sex != domain.SexFemale {
		return NewValidationError("sex must be male or female")
	}
	switch profile.BaselineActivity {
	case domain.ActivitySedentary, domain.ActivityLightlyActive, domain.ActivityModeratelyActive, domain.ActivityVeryActive, domain.ActivityExtraActive:
		return nil
	default:
		return NewValidationError("baseline activity must be one of sedentary, lightly_active, moderately_active, very_active, extra_active")
	}
}

func validateExercise(exercise domain.ExerciseEntry) error {
	if exercise.StepCount != nil && (*exercise.StepCount < 1 || *exercise.StepCount > 100000) {
		return NewValidationError("step count must be between 1 and 100000")
	}
	if exercise.DurationMinutes <= 0 || exercise.DurationMinutes > 1440 {
		return NewValidationError("duration must be between 1 and 1440 minutes")
	}
	if exercise.DistanceKm != nil && (*exercise.DistanceKm < 0 || *exercise.DistanceKm > 1000) {
		return NewValidationError("distance must be between 0 and 1000 km")
	}
	switch exercise.ActivityType {
	case domain.ExerciseDailyWalk:
		if exercise.StepCount == nil {
			return NewValidationError("daily walking requires a step count")
		}
		return nil
	case domain.ExerciseRunning, domain.ExerciseRoadBike, domain.ExerciseWalking, domain.ExerciseKettlebell, domain.ExerciseOtherCardio:
		if exercise.StepCount != nil {
			return NewValidationError("step count is only supported for daily_walking")
		}
		return nil
	default:
		return NewValidationError("activity type must be running, road_biking, walking, daily_walking, kettlebell, or other_cardio")
	}
}

func validateIntake(intake domain.IntakeDay) error {
	calories := []int{
		intake.BreakfastCalories,
		intake.LunchCalories,
		intake.DinnerCalories,
		intake.SnacksCalories,
	}
	for _, value := range calories {
		if value < 0 || value > 10000 {
			return NewValidationError("meal calories must be between 0 and 10000")
		}
	}
	return nil
}

func validateWeighIn(weighIn domain.WeighIn) error {
	if weighIn.WeightKg < 20 || weighIn.WeightKg > 400 {
		return NewValidationError("weight must be between 20 kg and 400 kg")
	}
	return nil
}
