package api

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"health-monitor/backend/internal/config"
	"health-monitor/backend/internal/domain"
	"health-monitor/backend/internal/service"
)

type Handler struct {
	config  config.Config
	service *service.HealthService
}

func NewHandler(cfg config.Config, svc *service.HealthService) http.Handler {
	handler := &Handler{
		config:  cfg,
		service: svc,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handler.handleHealth)
	mux.HandleFunc("GET /api/profile", handler.handleGetProfile)
	mux.HandleFunc("PUT /api/profile", handler.handlePutProfile)
	mux.HandleFunc("GET /api/exercises", handler.handleListExercises)
	mux.HandleFunc("POST /api/exercises", handler.handleCreateExercise)
	mux.HandleFunc("PUT /api/exercises/{id}", handler.handleUpdateExercise)
	mux.HandleFunc("DELETE /api/exercises/{id}", handler.handleDeleteExercise)
	mux.HandleFunc("GET /api/intake-days", handler.handleGetIntakeDay)
	mux.HandleFunc("POST /api/intake-days", handler.handleUpsertIntakeDay)
	mux.HandleFunc("GET /api/weigh-ins", handler.handleListWeighIns)
	mux.HandleFunc("POST /api/weigh-ins", handler.handleUpsertWeighIn)
	mux.HandleFunc("GET /api/dashboard", handler.handleDashboard)
	mux.HandleFunc("GET /api/export.csv", handler.handleExportCSV)
	mux.HandleFunc("GET /api/reports/weekly", handler.handleWeeklyReport)
	mux.HandleFunc("GET /api/reports/monthly", handler.handleMonthlyReport)
	mux.Handle("/", handler.staticHandler())

	return loggingMiddleware(corsMiddleware(cfg.CORSOrigin, mux))
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	profile, err := h.service.GetProfile(r.Context())
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if profile == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, toProfileResponse(*profile))
}

func (h *Handler) handlePutProfile(w http.ResponseWriter, r *http.Request) {
	var request profileRequest
	if err := decodeJSON(r, &request); err != nil {
		writeBadRequest(w, err)
		return
	}

	saved, err := h.service.SaveProfile(r.Context(), domain.Profile{
		Age:              request.Age,
		Sex:              domain.Sex(request.Sex),
		HeightCm:         request.HeightCm,
		CurrentWeightKg:  request.CurrentWeightKg,
		BaselineActivity: domain.BaselineActivity(request.BaselineActivity),
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toProfileResponse(*saved))
}

func (h *Handler) handleListExercises(w http.ResponseWriter, r *http.Request) {
	start, end, err := queryDateRange(r, false)
	if err != nil {
		writeBadRequest(w, err)
		return
	}

	exercises, err := h.service.ListExercises(r.Context(), start, end)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	response := make([]exerciseResponse, 0, len(exercises))
	for _, item := range exercises {
		response = append(response, toExerciseResponse(item))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleCreateExercise(w http.ResponseWriter, r *http.Request) {
	var request exerciseRequest
	if err := decodeJSON(r, &request); err != nil {
		writeBadRequest(w, err)
		return
	}

	day, err := domain.ParseDate(request.Date)
	if err != nil {
		writeBadRequest(w, fmt.Errorf("invalid date: %w", err))
		return
	}

	saved, err := h.service.LogExercise(r.Context(), domain.ExerciseEntry{
		Date:            day,
		ActivityType:    domain.ExerciseType(request.ActivityType),
		DurationMinutes: request.DurationMinutes,
		DistanceKm:      request.DistanceKm,
		StepCount:       request.StepCount,
		Notes:           request.Notes,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toExerciseResponse(*saved))
}

func (h *Handler) handleUpdateExercise(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeBadRequest(w, errors.New("exercise id must be a number"))
		return
	}

	var request exerciseRequest
	if err := decodeJSON(r, &request); err != nil {
		writeBadRequest(w, err)
		return
	}

	day, err := domain.ParseDate(request.Date)
	if err != nil {
		writeBadRequest(w, fmt.Errorf("invalid date: %w", err))
		return
	}

	saved, err := h.service.UpdateExercise(r.Context(), id, domain.ExerciseEntry{
		Date:            day,
		ActivityType:    domain.ExerciseType(request.ActivityType),
		DurationMinutes: request.DurationMinutes,
		DistanceKm:      request.DistanceKm,
		StepCount:       request.StepCount,
		Notes:           request.Notes,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toExerciseResponse(*saved))
}

func (h *Handler) handleDeleteExercise(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeBadRequest(w, errors.New("exercise id must be a number"))
		return
	}

	if err := h.service.DeleteExercise(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleGetIntakeDay(w http.ResponseWriter, r *http.Request) {
	value := r.URL.Query().Get("date")
	if value == "" {
		writeBadRequest(w, errors.New("date query parameter is required"))
		return
	}

	day, err := domain.ParseDate(value)
	if err != nil {
		writeBadRequest(w, fmt.Errorf("invalid date: %w", err))
		return
	}

	intake, err := h.service.GetIntakeDay(r.Context(), day)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	if intake == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, toIntakeResponse(*intake))
}

func (h *Handler) handleUpsertIntakeDay(w http.ResponseWriter, r *http.Request) {
	var request intakeRequest
	if err := decodeJSON(r, &request); err != nil {
		writeBadRequest(w, err)
		return
	}

	day, err := domain.ParseDate(request.Date)
	if err != nil {
		writeBadRequest(w, fmt.Errorf("invalid date: %w", err))
		return
	}

	saved, err := h.service.SaveIntakeDay(r.Context(), domain.IntakeDay{
		Date:              day,
		BreakfastCalories: request.BreakfastCalories,
		LunchCalories:     request.LunchCalories,
		DinnerCalories:    request.DinnerCalories,
		SnacksCalories:    request.SnacksCalories,
		Notes:             request.Notes,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toIntakeResponse(*saved))
}

func (h *Handler) handleListWeighIns(w http.ResponseWriter, r *http.Request) {
	start, end, err := queryDateRange(r, false)
	if err != nil {
		writeBadRequest(w, err)
		return
	}

	weighIns, err := h.service.ListWeighIns(r.Context(), start, end)
	if err != nil {
		writeInternalError(w, err)
		return
	}

	response := make([]weighInResponse, 0, len(weighIns))
	for _, item := range weighIns {
		response = append(response, toWeighInResponse(item))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleUpsertWeighIn(w http.ResponseWriter, r *http.Request) {
	var request weighInRequest
	if err := decodeJSON(r, &request); err != nil {
		writeBadRequest(w, err)
		return
	}

	day, err := domain.ParseDate(request.Date)
	if err != nil {
		writeBadRequest(w, fmt.Errorf("invalid date: %w", err))
		return
	}

	saved, err := h.service.SaveWeighIn(r.Context(), domain.WeighIn{
		Date:     day,
		WeightKg: request.WeightKg,
		Notes:    request.Notes,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toWeighInResponse(*saved))
}

func (h *Handler) handleDashboard(w http.ResponseWriter, r *http.Request) {
	day, err := queryDateParam(r, "date", time.Now())
	if err != nil {
		writeBadRequest(w, err)
		return
	}

	dashboard, err := h.service.Dashboard(r.Context(), day)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDashboardResponse(*dashboard))
}

func (h *Handler) handleWeeklyReport(w http.ResponseWriter, r *http.Request) {
	start, err := queryDateParam(r, "start", time.Now().AddDate(0, 0, -6))
	if err != nil {
		writeBadRequest(w, err)
		return
	}

	report, err := h.service.WeeklyReport(r.Context(), start)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toWeeklyReportResponse(*report))
}

func (h *Handler) handleMonthlyReport(w http.ResponseWriter, r *http.Request) {
	start, err := queryDateParam(r, "start", time.Now())
	if err != nil {
		writeBadRequest(w, err)
		return
	}

	months, err := queryIntParam(r, "months", 3)
	if err != nil {
		writeBadRequest(w, err)
		return
	}

	report, err := h.service.MonthlyReport(r.Context(), start, months)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toMonthlyReportResponse(*report))
}

func (h *Handler) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	export, err := h.service.ExportData(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}

	filename := fmt.Sprintf("health-monitor-export-%s.csv", domain.FormatDate(time.Now()))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		log.Printf("write csv bom: %v", err)
		return
	}
	if err := writeDataExportCSV(w, *export); err != nil {
		log.Printf("write data export csv: %v", err)
	}
}

func (h *Handler) staticHandler() http.Handler {
	if _, err := os.Stat(h.config.StaticDir); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		})
	}

	fileServer := http.FileServer(http.Dir(h.config.StaticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join(h.config.StaticDir, "index.html"))
			return
		}

		target := filepath.Join(h.config.StaticDir, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}

		http.ServeFile(w, r, filepath.Join(h.config.StaticDir, "index.html"))
	})
}

type profileRequest struct {
	Age              int     `json:"age"`
	Sex              string  `json:"sex"`
	HeightCm         int     `json:"heightCm"`
	CurrentWeightKg  float64 `json:"currentWeightKg"`
	BaselineActivity string  `json:"baselineActivity"`
}

type profileResponse struct {
	Age              int     `json:"age"`
	Sex              string  `json:"sex"`
	HeightCm         int     `json:"heightCm"`
	CurrentWeightKg  float64 `json:"currentWeightKg"`
	BaselineActivity string  `json:"baselineActivity"`
	UpdatedAt        string  `json:"updatedAt"`
}

type exerciseRequest struct {
	Date            string   `json:"date"`
	ActivityType    string   `json:"activityType"`
	DurationMinutes int      `json:"durationMinutes"`
	DistanceKm      *float64 `json:"distanceKm"`
	StepCount       *int     `json:"stepCount"`
	Notes           string   `json:"notes"`
}

type exerciseResponse struct {
	ID              int64    `json:"id"`
	Date            string   `json:"date"`
	ActivityType    string   `json:"activityType"`
	DurationMinutes int      `json:"durationMinutes"`
	DistanceKm      *float64 `json:"distanceKm"`
	StepCount       *int     `json:"stepCount"`
	Notes           string   `json:"notes"`
	CaloriesBurned  int      `json:"caloriesBurned"`
	CreatedAt       string   `json:"createdAt"`
}

type intakeRequest struct {
	Date              string `json:"date"`
	BreakfastCalories int    `json:"breakfastCalories"`
	LunchCalories     int    `json:"lunchCalories"`
	DinnerCalories    int    `json:"dinnerCalories"`
	SnacksCalories    int    `json:"snacksCalories"`
	Notes             string `json:"notes"`
}

type intakeResponse struct {
	Date              string `json:"date"`
	BreakfastCalories int    `json:"breakfastCalories"`
	LunchCalories     int    `json:"lunchCalories"`
	DinnerCalories    int    `json:"dinnerCalories"`
	SnacksCalories    int    `json:"snacksCalories"`
	Notes             string `json:"notes"`
	TotalCalories     int    `json:"totalCalories"`
	UpdatedAt         string `json:"updatedAt"`
}

type weighInRequest struct {
	Date     string  `json:"date"`
	WeightKg float64 `json:"weightKg"`
	Notes    string  `json:"notes"`
}

type weighInResponse struct {
	ID        int64   `json:"id"`
	Date      string  `json:"date"`
	WeightKg  float64 `json:"weightKg"`
	Notes     string  `json:"notes"`
	CreatedAt string  `json:"createdAt"`
}

type dailySummaryResponse struct {
	Date                string   `json:"date"`
	IntakeCalories      int      `json:"intakeCalories"`
	ExerciseCalories    int      `json:"exerciseCalories"`
	MaintenanceCalories int      `json:"maintenanceCalories"`
	TotalBurnCalories   int      `json:"totalBurnCalories"`
	DeficitCalories     int      `json:"deficitCalories"`
	ExpectedWeightKg    *float64 `json:"expectedWeightKg"`
	ActualWeightKg      *float64 `json:"actualWeightKg"`
}

type dashboardResponse struct {
	Date          string                 `json:"date"`
	Profile       *profileResponse       `json:"profile"`
	Intake        *intakeResponse        `json:"intake"`
	Exercises     []exerciseResponse     `json:"exercises"`
	Summary       dailySummaryResponse   `json:"summary"`
	LatestWeighIn *weighInResponse       `json:"latestWeighIn"`
	Trend         []dailySummaryResponse `json:"trend"`
}

type weeklyReportResponse struct {
	StartDate string                 `json:"startDate"`
	Days      []dailySummaryResponse `json:"days"`
}

type monthlyReportMonthResponse struct {
	Label                      string   `json:"label"`
	StartDate                  string   `json:"startDate"`
	EndDate                    string   `json:"endDate"`
	DaysLogged                 int      `json:"daysLogged"`
	WeighInCount               int      `json:"weighInCount"`
	TotalIntakeCalories        int      `json:"totalIntakeCalories"`
	TotalExerciseCalories      int      `json:"totalExerciseCalories"`
	TotalBurnCalories          int      `json:"totalBurnCalories"`
	NetCalories                int      `json:"netCalories"`
	AverageDailyIntakeCalories float64  `json:"averageDailyIntakeCalories"`
	AverageDailyBurnCalories   float64  `json:"averageDailyBurnCalories"`
	AverageDailyNetCalories    float64  `json:"averageDailyNetCalories"`
	StartWeightKg              *float64 `json:"startWeightKg"`
	EndWeightKg                *float64 `json:"endWeightKg"`
	WeightChangeKg             *float64 `json:"weightChangeKg"`
}

type monthlyReportResponse struct {
	StartDate  string                       `json:"startDate"`
	EndDate    string                       `json:"endDate"`
	Months     []monthlyReportMonthResponse `json:"months"`
	DailyTrend []dailySummaryResponse       `json:"dailyTrend"`
}

func toProfileResponse(profile domain.Profile) profileResponse {
	return profileResponse{
		Age:              profile.Age,
		Sex:              string(profile.Sex),
		HeightCm:         profile.HeightCm,
		CurrentWeightKg:  profile.CurrentWeightKg,
		BaselineActivity: string(profile.BaselineActivity),
		UpdatedAt:        profile.UpdatedAt.Format(time.RFC3339),
	}
}

func toExerciseResponse(exercise domain.ExerciseEntry) exerciseResponse {
	return exerciseResponse{
		ID:              exercise.ID,
		Date:            domain.FormatDate(exercise.Date),
		ActivityType:    string(exercise.ActivityType),
		DurationMinutes: exercise.DurationMinutes,
		DistanceKm:      exercise.DistanceKm,
		StepCount:       exercise.StepCount,
		Notes:           exercise.Notes,
		CaloriesBurned:  exercise.CaloriesBurned,
		CreatedAt:       exercise.CreatedAt.Format(time.RFC3339),
	}
}

func toIntakeResponse(intake domain.IntakeDay) intakeResponse {
	return intakeResponse{
		Date:              domain.FormatDate(intake.Date),
		BreakfastCalories: intake.BreakfastCalories,
		LunchCalories:     intake.LunchCalories,
		DinnerCalories:    intake.DinnerCalories,
		SnacksCalories:    intake.SnacksCalories,
		Notes:             intake.Notes,
		TotalCalories:     intake.TotalCalories(),
		UpdatedAt:         intake.UpdatedAt.Format(time.RFC3339),
	}
}

func toWeighInResponse(weighIn domain.WeighIn) weighInResponse {
	return weighInResponse{
		ID:        weighIn.ID,
		Date:      domain.FormatDate(weighIn.Date),
		WeightKg:  weighIn.WeightKg,
		Notes:     weighIn.Notes,
		CreatedAt: weighIn.CreatedAt.Format(time.RFC3339),
	}
}

func toDailySummaryResponse(summary domain.DailySummary) dailySummaryResponse {
	return dailySummaryResponse{
		Date:                domain.FormatDate(summary.Date),
		IntakeCalories:      summary.IntakeCalories,
		ExerciseCalories:    summary.ExerciseCalories,
		MaintenanceCalories: summary.MaintenanceCalories,
		TotalBurnCalories:   summary.TotalBurnCalories,
		DeficitCalories:     summary.DeficitCalories,
		ExpectedWeightKg:    summary.ExpectedWeightKg,
		ActualWeightKg:      summary.ActualWeightKg,
	}
}

func toDashboardResponse(dashboard domain.Dashboard) dashboardResponse {
	var profile *profileResponse
	if dashboard.Profile != nil {
		response := toProfileResponse(*dashboard.Profile)
		profile = &response
	}

	var intake *intakeResponse
	if dashboard.Intake != nil {
		response := toIntakeResponse(*dashboard.Intake)
		intake = &response
	}

	exercises := make([]exerciseResponse, 0, len(dashboard.Exercises))
	for _, item := range dashboard.Exercises {
		exercises = append(exercises, toExerciseResponse(item))
	}

	trend := make([]dailySummaryResponse, 0, len(dashboard.Trend))
	for _, item := range dashboard.Trend {
		trend = append(trend, toDailySummaryResponse(item))
	}

	var latestWeighIn *weighInResponse
	if dashboard.LatestWeighIn != nil {
		response := toWeighInResponse(*dashboard.LatestWeighIn)
		latestWeighIn = &response
	}

	return dashboardResponse{
		Date:          domain.FormatDate(dashboard.Date),
		Profile:       profile,
		Intake:        intake,
		Exercises:     exercises,
		Summary:       toDailySummaryResponse(dashboard.Summary),
		LatestWeighIn: latestWeighIn,
		Trend:         trend,
	}
}

func toWeeklyReportResponse(report domain.WeeklyReport) weeklyReportResponse {
	days := make([]dailySummaryResponse, 0, len(report.Days))
	for _, item := range report.Days {
		days = append(days, toDailySummaryResponse(item))
	}
	return weeklyReportResponse{
		StartDate: domain.FormatDate(report.StartDate),
		Days:      days,
	}
}

func toMonthlyReportMonthResponse(month domain.MonthlyReportMonth) monthlyReportMonthResponse {
	return monthlyReportMonthResponse{
		Label:                      month.Label,
		StartDate:                  domain.FormatDate(month.StartDate),
		EndDate:                    domain.FormatDate(month.EndDate),
		DaysLogged:                 month.DaysLogged,
		WeighInCount:               month.WeighInCount,
		TotalIntakeCalories:        month.TotalIntakeCalories,
		TotalExerciseCalories:      month.TotalExerciseCalories,
		TotalBurnCalories:          month.TotalBurnCalories,
		NetCalories:                month.NetCalories,
		AverageDailyIntakeCalories: month.AverageDailyIntakeCalories,
		AverageDailyBurnCalories:   month.AverageDailyBurnCalories,
		AverageDailyNetCalories:    month.AverageDailyNetCalories,
		StartWeightKg:              month.StartWeightKg,
		EndWeightKg:                month.EndWeightKg,
		WeightChangeKg:             month.WeightChangeKg,
	}
}

func toMonthlyReportResponse(report domain.MonthlyReport) monthlyReportResponse {
	months := make([]monthlyReportMonthResponse, 0, len(report.Months))
	for _, item := range report.Months {
		months = append(months, toMonthlyReportMonthResponse(item))
	}

	dailyTrend := make([]dailySummaryResponse, 0, len(report.DailyTrend))
	for _, item := range report.DailyTrend {
		dailyTrend = append(dailyTrend, toDailySummaryResponse(item))
	}

	return monthlyReportResponse{
		StartDate:  domain.FormatDate(report.StartDate),
		EndDate:    domain.FormatDate(report.EndDate),
		Months:     months,
		DailyTrend: dailyTrend,
	}
}

type dataExportCSVRow struct {
	date       string
	recordType string
	id         string
	values     []string
}

func writeDataExportCSV(output io.Writer, export domain.DataExport) error {
	writer := csv.NewWriter(output)
	header := []string{
		"record_type",
		"date",
		"id",
		"age",
		"sex",
		"height_cm",
		"current_weight_kg",
		"baseline_activity",
		"breakfast_calories",
		"lunch_calories",
		"dinner_calories",
		"snacks_calories",
		"total_calories",
		"activity_type",
		"duration_minutes",
		"distance_km",
		"step_count",
		"calories_burned",
		"weight_kg",
		"notes",
		"created_at",
		"updated_at",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	if export.Profile != nil {
		if err := writer.Write(profileExportCSVRow(*export.Profile)); err != nil {
			return err
		}
	}

	rows := make([]dataExportCSVRow, 0, len(export.IntakeDays)+len(export.Exercises)+len(export.WeighIns))
	for _, intake := range export.IntakeDays {
		date := domain.FormatDate(intake.Date)
		rows = append(rows, dataExportCSVRow{
			date:       date,
			recordType: "intake",
			values:     intakeExportCSVRow(intake, date),
		})
	}
	for _, exercise := range export.Exercises {
		date := domain.FormatDate(exercise.Date)
		id := strconv.FormatInt(exercise.ID, 10)
		rows = append(rows, dataExportCSVRow{
			date:       date,
			recordType: "exercise",
			id:         id,
			values:     exerciseExportCSVRow(exercise, date, id),
		})
	}
	for _, weighIn := range export.WeighIns {
		date := domain.FormatDate(weighIn.Date)
		id := strconv.FormatInt(weighIn.ID, 10)
		rows = append(rows, dataExportCSVRow{
			date:       date,
			recordType: "weigh_in",
			id:         id,
			values:     weighInExportCSVRow(weighIn, date, id),
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].date != rows[j].date {
			return rows[i].date < rows[j].date
		}
		if rows[i].recordType != rows[j].recordType {
			return rows[i].recordType < rows[j].recordType
		}
		return rows[i].id < rows[j].id
	})

	for _, row := range rows {
		if err := writer.Write(row.values); err != nil {
			return err
		}
	}

	writer.Flush()
	return writer.Error()
}

func profileExportCSVRow(profile domain.Profile) []string {
	return []string{
		"profile",
		"",
		strconv.FormatInt(profile.ID, 10),
		strconv.Itoa(profile.Age),
		string(profile.Sex),
		strconv.Itoa(profile.HeightCm),
		formatCSVFloat(profile.CurrentWeightKg),
		string(profile.BaselineActivity),
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		formatCSVTime(profile.CreatedAt),
		formatCSVTime(profile.UpdatedAt),
	}
}

func intakeExportCSVRow(intake domain.IntakeDay, date string) []string {
	return []string{
		"intake",
		date,
		"",
		"",
		"",
		"",
		"",
		"",
		strconv.Itoa(intake.BreakfastCalories),
		strconv.Itoa(intake.LunchCalories),
		strconv.Itoa(intake.DinnerCalories),
		strconv.Itoa(intake.SnacksCalories),
		strconv.Itoa(intake.TotalCalories()),
		"",
		"",
		"",
		"",
		"",
		"",
		intake.Notes,
		formatCSVTime(intake.CreatedAt),
		formatCSVTime(intake.UpdatedAt),
	}
}

func exerciseExportCSVRow(exercise domain.ExerciseEntry, date, id string) []string {
	return []string{
		"exercise",
		date,
		id,
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		string(exercise.ActivityType),
		strconv.Itoa(exercise.DurationMinutes),
		formatCSVFloatPointer(exercise.DistanceKm),
		formatCSVIntPointer(exercise.StepCount),
		strconv.Itoa(exercise.CaloriesBurned),
		"",
		exercise.Notes,
		formatCSVTime(exercise.CreatedAt),
		"",
	}
}

func weighInExportCSVRow(weighIn domain.WeighIn, date, id string) []string {
	return []string{
		"weigh_in",
		date,
		id,
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		"",
		formatCSVFloat(weighIn.WeightKg),
		weighIn.Notes,
		formatCSVTime(weighIn.CreatedAt),
		"",
	}
}

func formatCSVFloatPointer(value *float64) string {
	if value == nil {
		return ""
	}
	return formatCSVFloat(*value)
}

func formatCSVIntPointer(value *int) string {
	if value == nil {
		return ""
	}
	return strconv.Itoa(*value)
}

func formatCSVFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func formatCSVTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}

func queryDateParam(r *http.Request, key string, fallback time.Time) (time.Time, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return domain.NormalizeDate(fallback), nil
	}
	return domain.ParseDate(value)
}

func queryDateRange(r *http.Request, allowEmpty bool) (time.Time, time.Time, error) {
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")

	if start == "" && end == "" && allowEmpty {
		today := domain.NormalizeDate(time.Now())
		return today, today, nil
	}
	if start == "" || end == "" {
		return time.Time{}, time.Time{}, errors.New("start and end query parameters are required")
	}

	startDate, err := domain.ParseDate(start)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid start: %w", err)
	}
	endDate, err := domain.ParseDate(end)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid end: %w", err)
	}
	if endDate.Before(startDate) {
		return time.Time{}, time.Time{}, errors.New("end must be on or after start")
	}
	return startDate, endDate, nil
}

func queryIntParam(r *http.Request, key string, fallback int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: must be a number", key)
	}
	return parsed, nil
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func writeBadRequest(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}

func writeInternalError(w http.ResponseWriter, err error) {
	log.Printf("internal error: %v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func writeDomainError(w http.ResponseWriter, err error) {
	if service.IsValidationError(err) {
		writeBadRequest(w, err)
		return
	}
	if service.IsNotFoundError(err) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeInternalError(w, err)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func corsMiddleware(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %dms", r.Method, r.URL.Path, time.Since(start).Milliseconds())
	})
}
