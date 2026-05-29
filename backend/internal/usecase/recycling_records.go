package usecase

import (
	"errors"
	"math"
	"sort"
	"strings"
	"time"

	"green-trace/internal/models"
	"green-trace/internal/repository"
)

type RecyclingRecordUsecase struct {
	records *repository.RecyclingRecordRepository
}

func NewRecyclingRecordUsecase(records *repository.RecyclingRecordRepository) *RecyclingRecordUsecase {
	return &RecyclingRecordUsecase{records: records}
}

type CreateRecyclingRecordInput struct {
	UserID      uint64
	WasteTypeID uint64
	PointID     *uint64
	WeightKg    float64
	RecordedAt  time.Time
	Comment     string
}

type EffectTotals struct {
	CO2SavedKg       float64 `json:"co2_saved_kg"`
	WaterSavedLiters float64 `json:"water_saved_liters"`
	EnergySavedKWh   float64 `json:"energy_saved_kwh"`
	LandfillSavedKg  float64 `json:"landfill_saved_kg"`
}

type RecyclingRecordView struct {
	ID          uint64       `json:"id"`
	WasteTypeID uint64       `json:"waste_type_id"`
	WasteType   string       `json:"waste_type"`
	PointID     *uint64      `json:"point_id,omitempty"`
	PointName   string       `json:"point_name,omitempty"`
	WeightKg    float64      `json:"weight_kg"`
	RecordedAt  time.Time    `json:"recorded_at"`
	Comment     string       `json:"comment"`
	Effect      EffectTotals `json:"effect"`
}

type WasteTypeStat struct {
	WasteTypeID  uint64       `json:"waste_type_id"`
	WasteType    string       `json:"waste_type"`
	WeightKg     float64      `json:"weight_kg"`
	RecordsCount int          `json:"records_count"`
	Effect       EffectTotals `json:"effect"`
}

type MonthlyStat struct {
	Month        string       `json:"month"`
	WeightKg     float64      `json:"weight_kg"`
	RecordsCount int          `json:"records_count"`
	Effect       EffectTotals `json:"effect"`
}

type RecyclingStats struct {
	TotalWeightKg float64               `json:"total_weight_kg"`
	RecordsCount  int                   `json:"records_count"`
	Effect        EffectTotals          `json:"effect"`
	ByWasteType   []WasteTypeStat       `json:"by_waste_type"`
	ByMonth       []MonthlyStat         `json:"by_month"`
	RecentRecords []RecyclingRecordView `json:"recent_records"`
}

type Recommendation struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}

func (u *RecyclingRecordUsecase) Create(input CreateRecyclingRecordInput) (*models.RecyclingRecord, error) {
	if input.UserID == 0 {
		return nil, errors.New("user id is required")
	}

	if input.WasteTypeID == 0 {
		return nil, errors.New("waste type is required")
	}

	if input.WeightKg <= 0 {
		return nil, errors.New("weight must be greater than zero")
	}

	recordedAt := input.RecordedAt
	if recordedAt.IsZero() {
		recordedAt = time.Now()
	}

	record := &models.RecyclingRecord{
		UserID:      input.UserID,
		WasteTypeID: input.WasteTypeID,
		PointID:     input.PointID,
		WeightKg:    input.WeightKg,
		RecordedAt:  recordedAt,
		Comment:     input.Comment,
	}

	if err := u.records.Create(record); err != nil {
		return nil, err
	}

	return record, nil
}

func (u *RecyclingRecordUsecase) ListMine(userID uint64, limit int, offset int) ([]RecyclingRecordView, error) {
	records, err := u.records.List(repository.RecyclingRecordFilter{
		UserID: userID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	factors, err := u.effectFactorMap()
	if err != nil {
		return nil, err
	}

	return buildRecordViews(records, factors), nil
}

func (u *RecyclingRecordUsecase) DeleteMine(id uint64, userID uint64) error {
	if userID == 0 {
		return errors.New("user id is required")
	}

	return u.records.DeleteForUser(id, userID)
}

func (u *RecyclingRecordUsecase) Stats(userID uint64) (*RecyclingStats, error) {
	records, err := u.records.List(repository.RecyclingRecordFilter{
		UserID: userID,
	})
	if err != nil {
		return nil, err
	}

	factors, err := u.effectFactorMap()
	if err != nil {
		return nil, err
	}

	stats := buildStats(records, factors)

	return &stats, nil
}

func (u *RecyclingRecordUsecase) Recommendations(userID uint64) ([]Recommendation, error) {
	stats, err := u.Stats(userID)
	if err != nil {
		return nil, err
	}

	recommendations := make([]Recommendation, 0)

	if stats.RecordsCount == 0 {
		return []Recommendation{
			{
				Title:       "Начните с первой записи",
				Description: "Добавьте сдачу макулатуры, пластика или батареек, чтобы увидеть личный экологический эффект.",
				Priority:    "high",
			},
			{
				Title:       "Выделите место для раздельного сбора",
				Description: "Одна коробка для бумаги и отдельный контейнер для батареек помогают быстро закрепить привычку.",
				Priority:    "medium",
			},
		}, nil
	}

	if stats.TotalWeightKg < 10 {
		recommendations = append(recommendations, Recommendation{
			Title:       "Поставьте цель на 10 кг",
			Description: "До первого заметного рубежа осталось немного. Сфокусируйтесь на бумаге, стекле и пластике, которые часто накапливаются дома.",
			Priority:    "high",
		})
	}

	if !hasWasteType(stats.ByWasteType, "Батарейки") {
		recommendations = append(recommendations, Recommendation{
			Title:       "Добавьте безопасную сдачу батареек",
			Description: "Батарейки нельзя выбрасывать в общий мусор. Соберите их отдельно и сдайте в ближайший специализированный контейнер.",
			Priority:    "high",
		})
	}

	if !hasWasteType(stats.ByWasteType, "Органические отходы") {
		recommendations = append(recommendations, Recommendation{
			Title:       "Сократите органические отходы",
			Description: "Планируйте покупки и попробуйте компостирование, если у вас есть подходящие условия.",
			Priority:    "medium",
		})
	}

	if len(stats.ByWasteType) < 3 {
		recommendations = append(recommendations, Recommendation{
			Title:       "Расширьте раздельный сбор",
			Description: "Добавьте еще один тип отходов к регулярной сдаче, например стекло, металл или тетрапак.",
			Priority:    "medium",
		})
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, Recommendation{
			Title:       "Поддерживайте регулярность",
			Description: "Ваш учет уже разнообразный. Следующий шаг - фиксировать сдачу хотя бы раз в месяц и отслеживать динамику.",
			Priority:    "low",
		})
	}

	return recommendations, nil
}

func (u *RecyclingRecordUsecase) effectFactorMap() (map[string]models.WasteEffectFactor, error) {
	factors, err := u.records.ListEffectFactors()
	if err != nil {
		return nil, err
	}

	result := make(map[string]models.WasteEffectFactor, len(factors))
	for _, factor := range factors {
		result[normalizeWasteType(factor.WasteTypeName)] = factor
	}

	return result, nil
}

func buildStats(
	records []models.RecyclingRecord,
	factors map[string]models.WasteEffectFactor,
) RecyclingStats {
	stats := RecyclingStats{
		RecordsCount: len(records),
		ByWasteType:  make([]WasteTypeStat, 0),
		ByMonth:      make([]MonthlyStat, 0),
	}

	byWasteType := make(map[uint64]*WasteTypeStat)
	byMonth := make(map[string]*MonthlyStat)

	for _, record := range records {
		effect := calculateEffect(record, factors)
		stats.TotalWeightKg += record.WeightKg
		stats.Effect = addEffect(stats.Effect, effect)

		wasteTypeName := record.WasteType.Name
		wasteStat, exists := byWasteType[record.WasteTypeID]
		if !exists {
			wasteStat = &WasteTypeStat{
				WasteTypeID: record.WasteTypeID,
				WasteType:   wasteTypeName,
			}
			byWasteType[record.WasteTypeID] = wasteStat
		}

		wasteStat.WeightKg += record.WeightKg
		wasteStat.RecordsCount++
		wasteStat.Effect = addEffect(wasteStat.Effect, effect)

		month := record.RecordedAt.Format("2006-01")
		monthStat, exists := byMonth[month]
		if !exists {
			monthStat = &MonthlyStat{Month: month}
			byMonth[month] = monthStat
		}

		monthStat.WeightKg += record.WeightKg
		monthStat.RecordsCount++
		monthStat.Effect = addEffect(monthStat.Effect, effect)
	}

	for _, stat := range byWasteType {
		roundWasteTypeStat(stat)
		stats.ByWasteType = append(stats.ByWasteType, *stat)
	}

	for _, stat := range byMonth {
		roundMonthlyStat(stat)
		stats.ByMonth = append(stats.ByMonth, *stat)
	}

	sort.Slice(stats.ByWasteType, func(i, j int) bool {
		return stats.ByWasteType[i].WeightKg > stats.ByWasteType[j].WeightKg
	})

	sort.Slice(stats.ByMonth, func(i, j int) bool {
		return stats.ByMonth[i].Month < stats.ByMonth[j].Month
	})

	stats.TotalWeightKg = round2(stats.TotalWeightKg)
	stats.Effect = roundEffect(stats.Effect)
	stats.RecentRecords = buildRecordViews(limitRecords(records, 8), factors)

	return stats
}

func buildRecordViews(
	records []models.RecyclingRecord,
	factors map[string]models.WasteEffectFactor,
) []RecyclingRecordView {
	result := make([]RecyclingRecordView, 0, len(records))

	for _, record := range records {
		pointName := ""
		if record.Point != nil {
			pointName = record.Point.Name
		}

		result = append(result, RecyclingRecordView{
			ID:          record.ID,
			WasteTypeID: record.WasteTypeID,
			WasteType:   record.WasteType.Name,
			PointID:     record.PointID,
			PointName:   pointName,
			WeightKg:    round2(record.WeightKg),
			RecordedAt:  record.RecordedAt,
			Comment:     record.Comment,
			Effect:      calculateEffect(record, factors),
		})
	}

	return result
}

func calculateEffect(
	record models.RecyclingRecord,
	factors map[string]models.WasteEffectFactor,
) EffectTotals {
	factor, exists := factors[normalizeWasteType(record.WasteType.Name)]
	if !exists {
		factor = models.WasteEffectFactor{
			CO2KgPerKg:       0.5,
			WaterLitersPerKg: 3,
			EnergyKWhPerKg:   1,
			LandfillKgPerKg:  1,
		}
	}

	return roundEffect(EffectTotals{
		CO2SavedKg:       record.WeightKg * factor.CO2KgPerKg,
		WaterSavedLiters: record.WeightKg * factor.WaterLitersPerKg,
		EnergySavedKWh:   record.WeightKg * factor.EnergyKWhPerKg,
		LandfillSavedKg:  record.WeightKg * factor.LandfillKgPerKg,
	})
}

func addEffect(a EffectTotals, b EffectTotals) EffectTotals {
	return EffectTotals{
		CO2SavedKg:       a.CO2SavedKg + b.CO2SavedKg,
		WaterSavedLiters: a.WaterSavedLiters + b.WaterSavedLiters,
		EnergySavedKWh:   a.EnergySavedKWh + b.EnergySavedKWh,
		LandfillSavedKg:  a.LandfillSavedKg + b.LandfillSavedKg,
	}
}

func roundEffect(effect EffectTotals) EffectTotals {
	return EffectTotals{
		CO2SavedKg:       round2(effect.CO2SavedKg),
		WaterSavedLiters: round2(effect.WaterSavedLiters),
		EnergySavedKWh:   round2(effect.EnergySavedKWh),
		LandfillSavedKg:  round2(effect.LandfillSavedKg),
	}
}

func roundWasteTypeStat(stat *WasteTypeStat) {
	stat.WeightKg = round2(stat.WeightKg)
	stat.Effect = roundEffect(stat.Effect)
}

func roundMonthlyStat(stat *MonthlyStat) {
	stat.WeightKg = round2(stat.WeightKg)
	stat.Effect = roundEffect(stat.Effect)
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func normalizeWasteType(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func hasWasteType(stats []WasteTypeStat, wasteType string) bool {
	target := normalizeWasteType(wasteType)

	for _, stat := range stats {
		if normalizeWasteType(stat.WasteType) == target {
			return true
		}
	}

	return false
}

func limitRecords(records []models.RecyclingRecord, limit int) []models.RecyclingRecord {
	if len(records) <= limit {
		return records
	}

	return records[:limit]
}
