package bot

import (
	"context"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Bot struct {
	api          *tgbotapi.BotAPI
	db           *pgxpool.Pool
	recordStates map[int64]*RecordDraft
}

type Point struct {
	ID           int64
	Name         string
	Address      string
	Latitude     float64
	Longitude    float64
	WorkSchedule string
	Contacts     string
	WasteTypes   string
	DistanceKm   float64
}

type Event struct {
	Title       string
	Description string
	EventType   string
	Address     string
	StartTime   string
	Organizer   string
}

type WasteTypeOption struct {
	ID   int64
	Name string
	Icon string
}

type RecordStep string

const (
	RecordStepWasteType RecordStep = "waste_type"
	RecordStepWeight    RecordStep = "weight"
)

type RecordDraft struct {
	Step          RecordStep
	WasteTypeID   int64
	WasteTypeName string
}

type EcoStats struct {
	TotalWeightKg     float64
	RecordsCount      int64
	CO2SavedKg        float64
	WaterSavedLiters  float64
	EnergySavedKWh    float64
	LandfillSavedKg   float64
	FavoriteWasteType string
	FavoriteWasteKg   float64
}

type Rank struct {
	Name      string
	MinWeight float64
}

var ranks = []Rank{
	{"Новичок", 0},
	{"Сортировщик", 5},
	{"Эко-навигатор", 15},
	{"Хранитель района", 35},
	{"Герой переработки", 75},
	{"Легенда Зеленого следа", 150},
}

func New(ctx context.Context, token string, dsn string) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(ctx); err != nil {
		return nil, err
	}

	log.Printf("telegram bot authorized as @%s", api.Self.UserName)

	return &Bot{
		api:          api,
		db:           db,
		recordStates: make(map[int64]*RecordDraft),
	}, nil
}

func (b *Bot) Run(ctx context.Context) error {
	defer b.db.Close()

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60

	updates := b.api.GetUpdatesChan(updateConfig)

	log.Println("telegram bot started")

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case update := <-updates:
			if update.Message != nil {
				b.handleMessage(ctx, update.Message)
			}
		}
	}
}

func (b *Bot) handleMessage(ctx context.Context, message *tgbotapi.Message) {
	if message.Location != nil {
		b.handleLocation(ctx, message)
		return
	}

	if message.IsCommand() {
		switch message.Command() {
		case "start":
			delete(b.recordStates, message.Chat.ID)
			b.sendMainMenu(message.Chat.ID)

		case "help":
			b.sendHelp(message.Chat.ID)

		case "tip":
			b.sendEcoTip(ctx, message.Chat.ID)

		case "events":
			b.sendEvents(ctx, message.Chat.ID)

		case "points":
			b.askLocation(message.Chat.ID)

		case "add_record":
			b.askWasteType(ctx, message.Chat.ID)

		case "stats":
			b.sendEcoStats(ctx, message)

		case "rank":
			b.sendRank(ctx, message)

		case "link":
			b.handleLinkCommand(ctx, message)

		case "sync":
			b.sendSyncHelp(message.Chat.ID)

		case "cancel":
			delete(b.recordStates, message.Chat.ID)
			b.sendText(message.Chat.ID, "Действие отменено.")
			b.sendMainMenu(message.Chat.ID)

		default:
			b.sendText(message.Chat.ID, "Команда не найдена. Нажмите /help.")
			b.sendMainMenu(message.Chat.ID)
		}

		return
	}

	if draft, exists := b.recordStates[message.Chat.ID]; exists {
		if isMainMenuButton(message.Text) && message.Text != "➕ Добавить" {
			delete(b.recordStates, message.Chat.ID)
			b.handleMenuAction(ctx, message)
			return
		}

		b.handleRecordInput(ctx, message, draft)
		return
	}

	b.handleMenuAction(ctx, message)
}

func (b *Bot) handleMenuAction(ctx context.Context, message *tgbotapi.Message) {
	switch message.Text {
	case "📍 Пункты приема":
		b.askLocation(message.Chat.ID)

	case "📍 Геолокация":
		b.askLocation(message.Chat.ID)

	case "➕ Добавить":
		b.askWasteType(ctx, message.Chat.ID)

	case "📊 Статистика":
		b.sendEcoStats(ctx, message)

	case "🏅 Звание":
		b.sendRank(ctx, message)

	case "🌱 Эко-совет":
		b.sendEcoTip(ctx, message.Chat.ID)

	case "📅 События":
		b.sendEvents(ctx, message.Chat.ID)

	case "ℹ️ Помощь":
		b.sendHelp(message.Chat.ID)

	case "🔗 Связать":
		b.sendSyncHelp(message.Chat.ID)

	default:
		b.sendText(message.Chat.ID, "Используйте кнопки меню ниже 👇")
		b.sendMainMenu(message.Chat.ID)
	}
}

func isMainMenuButton(text string) bool {
	switch text {
	case "📍 Пункты приема",
		"📍 Геолокация",
		"➕ Добавить",
		"📊 Статистика",
		"🏅 Звание",
		"🌱 Эко-совет",
		"📅 События",
		"ℹ️ Помощь",
		"🔗 Связать":
		return true
	default:
		return false
	}
}

func (b *Bot) sendMainMenu(chatID int64) {
	locationButton := tgbotapi.NewKeyboardButton("📍 Пункты приема")
	locationButton.RequestLocation = true

	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(locationButton),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("➕ Добавить"),
			tgbotapi.NewKeyboardButton("📊 Статистика"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🏅 Звание"),
			tgbotapi.NewKeyboardButton("🌱 Эко-совет"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("📅 События"),
			tgbotapi.NewKeyboardButton("🔗 Связать"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("ℹ️ Помощь"),
		),
	)

	keyboard.ResizeKeyboard = true

	text := "Привет! Я бот «Зеленый след» 🌿\n\n" +
		"Выберите действие в меню ниже."

	message := tgbotapi.NewMessage(chatID, text)
	message.ReplyMarkup = keyboard

	b.send(message)
}

func (b *Bot) askLocation(chatID int64) {
	locationButton := tgbotapi.NewKeyboardButton("📍 Геолокация")
	locationButton.RequestLocation = true

	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(locationButton),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("ℹ️ Помощь"),
		),
	)

	keyboard.ResizeKeyboard = true
	keyboard.OneTimeKeyboard = true

	message := tgbotapi.NewMessage(
		chatID,
		"Отправьте геолокацию, и я покажу ближайшие пункты приема вторсырья.",
	)
	message.ReplyMarkup = keyboard

	b.send(message)
}

func (b *Bot) handleLocation(ctx context.Context, message *tgbotapi.Message) {
	lat := message.Location.Latitude
	lng := message.Location.Longitude

	points, err := b.getNearbyPoints(ctx, lat, lng, 5)
	if err != nil {
		log.Println("get nearby points error:", err)
		b.sendText(message.Chat.ID, "Не удалось найти ближайшие точки. Попробуйте позже.")
		b.sendMainMenu(message.Chat.ID)
		return
	}

	if len(points) == 0 {
		b.sendText(message.Chat.ID, "Рядом пока нет добавленных пунктов приема.")
		b.sendMainMenu(message.Chat.ID)
		return
	}

	var builder strings.Builder
	builder.WriteString("📍 Ближайшие пункты приема\n\n")

	for index, point := range points {
		mapLink := fmt.Sprintf(
			"https://yandex.ru/maps/?pt=%f,%f&z=16&l=map",
			point.Longitude,
			point.Latitude,
		)

		builder.WriteString(fmt.Sprintf(
			"%d. %s\n📌 %s\n♻️ %s\n🕒 %s\n📏 %.1f км\n🗺 %s\n\n",
			index+1,
			point.Name,
			point.Address,
			emptyFallback(point.WasteTypes, "не указано"),
			emptyFallback(point.WorkSchedule, "не указан"),
			point.DistanceKm,
			mapLink,
		))
	}

	b.sendText(message.Chat.ID, builder.String())
	b.sendMainMenu(message.Chat.ID)
}

func (b *Bot) sendEcoTip(ctx context.Context, chatID int64) {
	tip, err := b.getEcoTip(ctx)
	if err != nil {
		log.Println("get eco tip error:", err)
		tip = getFallbackEcoTip()
	}

	b.sendText(chatID, "🌱 Эко-совет\n\n"+tip)
}

func (b *Bot) sendEvents(ctx context.Context, chatID int64) {
	events, err := b.getUpcomingEvents(ctx, 5)
	if err != nil {
		log.Println("get events error:", err)
		b.sendText(chatID, "Не удалось загрузить события. Попробуйте позже.")
		return
	}

	if len(events) == 0 {
		b.sendText(chatID, "Пока нет ближайших экологических событий.")
		return
	}

	var builder strings.Builder
	builder.WriteString("📅 Ближайшие события\n\n")

	for index, event := range events {
		builder.WriteString(fmt.Sprintf(
			"%d. %s\n📍 %s\n🕒 %s\n👥 %s\n📝 %s\n\n",
			index+1,
			event.Title,
			emptyFallback(event.Address, "Адрес не указан"),
			event.StartTime,
			emptyFallback(event.Organizer, "Организатор не указан"),
			emptyFallback(event.Description, "Описание отсутствует"),
		))
	}

	b.sendText(chatID, builder.String())
}

func (b *Bot) sendHelp(chatID int64) {
	text := "ℹ️ Помощь\n\n" +
		"📍 Пункты приема — отправьте геолокацию, бот покажет ближайшие точки.\n" +
		"➕ Добавить — внесите отходы, сданные на переработку.\n" +
		"📊 Статистика — общий вес и экологический эффект.\n" +
		"🏅 Звание — ваш уровень и прогресс.\n" +
		"🌱 Эко-совет — случайный полезный совет.\n" +
		"📅 События — ближайшие эко-мероприятия.\n\n" +
		"Команды:\n" +
		"/start — открыть меню\n" +
		"/points — найти пункты приема\n" +
		"/add_record — добавить переработку\n" +
		"/stats — статистика\n" +
		"/rank — звание\n" +
		"/tip — эко-совет\n" +
		"/events — события\n" +
		"/link email@example.com — привязать Telegram к аккаунту сайта\n" +
		"/cancel — отмена\n" +
		"/help — помощь"

	b.sendText(chatID, text)
	b.sendMainMenu(chatID)
}

func (b *Bot) handleLinkCommand(ctx context.Context, message *tgbotapi.Message) {
	parts := strings.Fields(message.Text)

	if len(parts) < 2 {
		b.sendText(message.Chat.ID, "Укажите email аккаунта.\n\nПример:\n/link test@mail.ru")
		return
	}

	email := strings.TrimSpace(parts[1])

	if message.From == nil {
		b.sendText(message.Chat.ID, "Не удалось определить Telegram-пользователя.")
		return
	}

	telegramID := message.From.ID

	var targetUserID int64
	err := b.db.QueryRow(ctx, `
		SELECT id
		FROM users
		WHERE email = $1
	`, email).Scan(&targetUserID)

	if err != nil {
		b.sendText(message.Chat.ID, "Пользователь с таким email не найден.")
		return
	}

	var tempUserID int64
	err = b.db.QueryRow(ctx, `
		SELECT id
		FROM users
		WHERE telegram_id = $1
	`, telegramID).Scan(&tempUserID)

	if err == nil && tempUserID != targetUserID {
		_, _ = b.db.Exec(ctx, `
			UPDATE recycling_records
			SET user_id = $1
			WHERE user_id = $2
		`, targetUserID, tempUserID)

		_, _ = b.db.Exec(ctx, `
			DELETE FROM users
			WHERE id = $1
		`, tempUserID)
	}

	_, err = b.db.Exec(ctx, `
		UPDATE users
		SET telegram_id = $1,
		    updated_at = NOW()
		WHERE id = $2
	`, telegramID, targetUserID)

	if err != nil {
		log.Println("link user error:", err)
		b.sendText(message.Chat.ID, "Не удалось привязать аккаунт.")
		return
	}

	b.sendText(message.Chat.ID, "✅ Telegram успешно привязан к аккаунту сайта.")
	b.sendMainMenu(message.Chat.ID)
}

func (b *Bot) askWasteType(ctx context.Context, chatID int64) {
	wasteTypes, err := b.getWasteTypes(ctx)
	if err != nil {
		log.Println("get waste types error:", err)
		b.sendText(chatID, "Не удалось загрузить типы отходов. Попробуйте позже.")
		b.sendMainMenu(chatID)
		return
	}

	if len(wasteTypes) == 0 {
		b.sendText(chatID, "Справочник типов отходов пока пуст.")
		b.sendMainMenu(chatID)
		return
	}

	b.recordStates[chatID] = &RecordDraft{
		Step: RecordStepWasteType,
	}

	var builder strings.Builder
	builder.WriteString("➕ Добавление переработки\n\n")
	builder.WriteString("Выберите тип отходов. Отправьте номер:\n\n")

	for index, wasteType := range wasteTypes {
		icon := emptyFallback(wasteType.Icon, "♻️")
		builder.WriteString(fmt.Sprintf("%d. %s %s\n", index+1, icon, wasteType.Name))
	}

	builder.WriteString("\nДля отмены отправьте /cancel или нажмите «Отмена».")

	message := tgbotapi.NewMessage(chatID, builder.String())
	message.ReplyMarkup = cancelKeyboard()

	b.send(message)
}

func (b *Bot) handleRecordInput(ctx context.Context, message *tgbotapi.Message, draft *RecordDraft) {
	if message.Text == "Отмена" {
		delete(b.recordStates, message.Chat.ID)
		b.sendText(message.Chat.ID, "Действие отменено.")
		b.sendMainMenu(message.Chat.ID)
		return
	}

	switch draft.Step {
	case RecordStepWasteType:
		b.handleWasteTypeChoice(ctx, message, draft)

	case RecordStepWeight:
		b.handleWeightInput(ctx, message, draft)

	default:
		delete(b.recordStates, message.Chat.ID)
		b.sendText(message.Chat.ID, "Сценарий добавления сброшен. Попробуйте еще раз.")
		b.sendMainMenu(message.Chat.ID)
	}
}

func (b *Bot) handleWasteTypeChoice(ctx context.Context, message *tgbotapi.Message, draft *RecordDraft) {
	choice, err := strconv.Atoi(strings.TrimSpace(message.Text))
	if err != nil {
		b.sendText(message.Chat.ID, "Отправьте номер типа отходов из списка.")
		return
	}

	wasteTypes, err := b.getWasteTypes(ctx)
	if err != nil {
		log.Println("get waste types error:", err)
		delete(b.recordStates, message.Chat.ID)
		b.sendText(message.Chat.ID, "Не удалось загрузить типы отходов. Попробуйте позже.")
		b.sendMainMenu(message.Chat.ID)
		return
	}

	if choice < 1 || choice > len(wasteTypes) {
		b.sendText(message.Chat.ID, "Такого номера нет. Отправьте корректный номер.")
		return
	}

	selected := wasteTypes[choice-1]
	draft.Step = RecordStepWeight
	draft.WasteTypeID = selected.ID
	draft.WasteTypeName = selected.Name

	b.sendText(
		message.Chat.ID,
		fmt.Sprintf("Выбрано: %s.\nТеперь отправьте вес в кг, например: 2.5", selected.Name),
	)
}

func (b *Bot) handleWeightInput(ctx context.Context, message *tgbotapi.Message, draft *RecordDraft) {
	rawWeight := strings.ReplaceAll(strings.TrimSpace(message.Text), ",", ".")
	weightKg, err := strconv.ParseFloat(rawWeight, 64)

	if err != nil || weightKg <= 0 {
		b.sendText(message.Chat.ID, "Отправьте вес числом больше нуля. Например: 1.5")
		return
	}

	userID, err := b.ensureTelegramUser(ctx, message)
	if err != nil {
		log.Println("ensure telegram user error:", err)
		delete(b.recordStates, message.Chat.ID)
		b.sendText(message.Chat.ID, "Не удалось сохранить пользователя. Попробуйте позже.")
		b.sendMainMenu(message.Chat.ID)
		return
	}

	if err := b.createRecyclingRecord(ctx, userID, draft.WasteTypeID, weightKg); err != nil {
		log.Println("create recycling record error:", err)
		delete(b.recordStates, message.Chat.ID)
		b.sendText(message.Chat.ID, "Не удалось сохранить запись. Попробуйте позже.")
		b.sendMainMenu(message.Chat.ID)
		return
	}

	delete(b.recordStates, message.Chat.ID)

	b.sendText(
		message.Chat.ID,
		fmt.Sprintf("Готово ✅\nДобавлено: %s — %.2f кг.", draft.WasteTypeName, weightKg),
	)

	b.sendEcoStats(ctx, message)
	b.sendMainMenu(message.Chat.ID)
}

func (b *Bot) sendEcoStats(ctx context.Context, message *tgbotapi.Message) {
	userID, err := b.ensureTelegramUser(ctx, message)
	if err != nil {
		log.Println("ensure telegram user error:", err)
		b.sendText(message.Chat.ID, "Не удалось загрузить профиль. Попробуйте позже.")
		return
	}

	stats, err := b.getEcoStats(ctx, userID)
	if err != nil {
		log.Println("get eco stats error:", err)
		b.sendText(message.Chat.ID, "Не удалось загрузить статистику. Попробуйте позже.")
		return
	}

	rank, nextRank, leftKg := getRankProgress(stats.TotalWeightKg)

	if stats.RecordsCount == 0 {
		b.sendText(
			message.Chat.ID,
			"📊 Статистика\n\nЗаписей пока нет. Нажмите «➕ Добавить».\n\n🏅 Текущее звание: "+rank.Name,
		)
		return
	}

	text := fmt.Sprintf(
		"📊 Статистика\n\n"+
			"♻️ Всего переработано: %.2f кг\n"+
			"🧾 Записей: %d\n"+
			"🌍 CO2 сэкономлено: %.2f кг\n"+
			"💧 Воды сэкономлено: %.0f л\n"+
			"⚡ Энергии сэкономлено: %.2f кВт⋅ч\n"+
			"🗑️ Не попало на полигон: %.2f кг\n\n"+
			"🏅 Звание: %s",
		stats.TotalWeightKg,
		stats.RecordsCount,
		stats.CO2SavedKg,
		stats.WaterSavedLiters,
		stats.EnergySavedKWh,
		stats.LandfillSavedKg,
		rank.Name,
	)

	if nextRank != nil {
		text += fmt.Sprintf(
			"\n🎯 До звания «%s»: %.2f кг",
			nextRank.Name,
			leftKg,
		)
	} else {
		text += "\n🎯 Вы достигли максимального звания!"
	}

	if stats.FavoriteWasteType != "" {
		text += fmt.Sprintf(
			"\n\n⭐ Больше всего сдано: %s — %.2f кг",
			stats.FavoriteWasteType,
			stats.FavoriteWasteKg,
		)
	}

	b.sendText(message.Chat.ID, text)
}

func (b *Bot) sendRank(ctx context.Context, message *tgbotapi.Message) {
	userID, err := b.ensureTelegramUser(ctx, message)
	if err != nil {
		log.Println("ensure telegram user error:", err)
		b.sendText(message.Chat.ID, "Не удалось загрузить профиль. Попробуйте позже.")
		return
	}

	stats, err := b.getEcoStats(ctx, userID)
	if err != nil {
		log.Println("get eco stats error:", err)
		b.sendText(message.Chat.ID, "Не удалось загрузить звание. Попробуйте позже.")
		return
	}

	rank, nextRank, leftKg := getRankProgress(stats.TotalWeightKg)

	text := fmt.Sprintf(
		"🏅 Звание\n\n"+
			"Текущее: %s\n"+
			"♻️ Переработано: %.2f кг",
		rank.Name,
		stats.TotalWeightKg,
	)

	if nextRank != nil {
		progress := 0.0
		if nextRank.MinWeight > rank.MinWeight {
			progress = ((stats.TotalWeightKg - rank.MinWeight) / (nextRank.MinWeight - rank.MinWeight)) * 100
			progress = math.Max(0, math.Min(100, progress))
		}

		text += fmt.Sprintf(
			"\n\nСледующее: %s\n🎯 Осталось: %.2f кг\n📈 Прогресс: %.0f%%",
			nextRank.Name,
			leftKg,
			progress,
		)
	} else {
		text += "\n\n🎯 Вы достигли максимального уровня!"
	}

	b.sendText(message.Chat.ID, text)
}

func getRankProgress(weight float64) (current Rank, next *Rank, leftKg float64) {
	current = ranks[0]

	for i := range ranks {
		if weight >= ranks[i].MinWeight {
			current = ranks[i]
		}
	}

	for i := range ranks {
		if ranks[i].MinWeight > weight {
			next = &ranks[i]
			leftKg = math.Max(ranks[i].MinWeight-weight, 0)
			return current, next, leftKg
		}
	}

	return current, nil, 0
}

func (b *Bot) getNearbyPoints(ctx context.Context, lat float64, lng float64, limit int) ([]Point, error) {
	rows, err := b.db.Query(ctx, `
		SELECT
			rp.id,
			rp.name,
			rp.address,
			rp.latitude,
			rp.longitude,
			COALESCE(rp.work_schedule, ''),
			COALESCE(rp.contacts, ''),
			COALESCE(string_agg(DISTINCT wt.name, ', '), '') AS waste_types,
			(
				6371 * acos(
					LEAST(1, GREATEST(-1,
						cos(radians($1)) *
						cos(radians(rp.latitude)) *
						cos(radians(rp.longitude) - radians($2)) +
						sin(radians($1)) *
						sin(radians(rp.latitude))
					))
				)
			) AS distance_km
		FROM recycling_points rp
		LEFT JOIN point_waste_types pwt ON pwt.point_id = rp.id
		LEFT JOIN waste_types wt ON wt.id = pwt.waste_type_id
		WHERE rp.status = 'active'
		GROUP BY rp.id
		ORDER BY distance_km ASC
		LIMIT $3
	`, lat, lng, limit)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	points := make([]Point, 0)

	for rows.Next() {
		var point Point

		if err := rows.Scan(
			&point.ID,
			&point.Name,
			&point.Address,
			&point.Latitude,
			&point.Longitude,
			&point.WorkSchedule,
			&point.Contacts,
			&point.WasteTypes,
			&point.DistanceKm,
		); err != nil {
			return nil, err
		}

		if math.IsNaN(point.DistanceKm) {
			point.DistanceKm = 0
		}

		points = append(points, point)
	}

	return points, rows.Err()
}

func (b *Bot) getWasteTypes(ctx context.Context) ([]WasteTypeOption, error) {
	rows, err := b.db.Query(ctx, `
		SELECT id, name, COALESCE(icon, '')
		FROM waste_types
		ORDER BY id ASC
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	wasteTypes := make([]WasteTypeOption, 0)

	for rows.Next() {
		var wasteType WasteTypeOption

		if err := rows.Scan(&wasteType.ID, &wasteType.Name, &wasteType.Icon); err != nil {
			return nil, err
		}

		wasteTypes = append(wasteTypes, wasteType)
	}

	return wasteTypes, rows.Err()
}

func (b *Bot) ensureTelegramUser(ctx context.Context, message *tgbotapi.Message) (int64, error) {
	if message.From == nil {
		return 0, fmt.Errorf("telegram user is missing")
	}

	telegramID := message.From.ID

	var existingUserID int64
	err := b.db.QueryRow(ctx, `
		SELECT id
		FROM users
		WHERE telegram_id = $1
	`, telegramID).Scan(&existingUserID)

	if err == nil {
		return existingUserID, nil
	}

	name := strings.TrimSpace(message.From.FirstName + " " + message.From.LastName)

	if name == "" {
		name = message.From.UserName
	}

	if name == "" {
		name = fmt.Sprintf("Telegram %d", telegramID)
	}

	email := fmt.Sprintf("telegram_%d@telegram.local", telegramID)

	var userID int64

	err = b.db.QueryRow(ctx, `
		INSERT INTO users (
			email,
			password_hash,
			name,
			telegram_id
		)
		VALUES ($1, 'telegram-login-disabled', $2, $3)
		ON CONFLICT (telegram_id)
		DO UPDATE SET
			name = EXCLUDED.name,
			updated_at = NOW()
		RETURNING id
	`, email, name, telegramID).Scan(&userID)

	return userID, err
}

func (b *Bot) createRecyclingRecord(
	ctx context.Context,
	userID int64,
	wasteTypeID int64,
	weightKg float64,
) error {
	_, err := b.db.Exec(ctx, `
		INSERT INTO recycling_records (
			user_id,
			waste_type_id,
			weight_kg,
			recorded_at,
			comment
		)
		VALUES ($1, $2, $3, NOW(), 'Добавлено через Telegram-бота')
	`, userID, wasteTypeID, weightKg)

	return err
}

func (b *Bot) getEcoStats(ctx context.Context, userID int64) (*EcoStats, error) {
	stats := &EcoStats{}

	err := b.db.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(rr.weight_kg), 0),
			COUNT(rr.id),
			COALESCE(SUM(rr.weight_kg * COALESCE(wef.co2_kg_per_kg, 0.5)), 0),
			COALESCE(SUM(rr.weight_kg * COALESCE(wef.water_liters_per_kg, 3)), 0),
			COALESCE(SUM(rr.weight_kg * COALESCE(wef.energy_kwh_per_kg, 1)), 0),
			COALESCE(SUM(rr.weight_kg * COALESCE(wef.landfill_kg_per_kg, 1)), 0)
		FROM recycling_records rr
		JOIN waste_types wt ON wt.id = rr.waste_type_id
		LEFT JOIN waste_effect_factors wef ON LOWER(wef.waste_type_name) = LOWER(wt.name)
		WHERE rr.user_id = $1
	`, userID).Scan(
		&stats.TotalWeightKg,
		&stats.RecordsCount,
		&stats.CO2SavedKg,
		&stats.WaterSavedLiters,
		&stats.EnergySavedKWh,
		&stats.LandfillSavedKg,
	)

	if err != nil {
		return nil, err
	}

	if stats.RecordsCount == 0 {
		return stats, nil
	}

	err = b.db.QueryRow(ctx, `
		SELECT wt.name, SUM(rr.weight_kg) AS total_weight
		FROM recycling_records rr
		JOIN waste_types wt ON wt.id = rr.waste_type_id
		WHERE rr.user_id = $1
		GROUP BY wt.name
		ORDER BY total_weight DESC
		LIMIT 1
	`, userID).Scan(&stats.FavoriteWasteType, &stats.FavoriteWasteKg)

	if err != nil {
		return nil, err
	}

	return stats, nil
}

func (b *Bot) getEcoTip(ctx context.Context) (string, error) {
	var tip string

	err := b.db.QueryRow(ctx, `
		SELECT content
		FROM eco_tips
		WHERE is_active = true
		ORDER BY random()
		LIMIT 1
	`).Scan(&tip)

	return tip, err
}

func (b *Bot) getUpcomingEvents(ctx context.Context, limit int) ([]Event, error) {
	rows, err := b.db.Query(ctx, `
		SELECT
			title,
			COALESCE(description, ''),
			event_type,
			COALESCE(address, ''),
			to_char(start_time, 'DD.MM.YYYY HH24:MI'),
			COALESCE(organizer, '')
		FROM events
		WHERE status IN ('upcoming', 'ongoing')
		  AND start_time >= NOW() - INTERVAL '1 day'
		ORDER BY start_time ASC
		LIMIT $1
	`, limit)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	events := make([]Event, 0)

	for rows.Next() {
		var event Event

		if err := rows.Scan(
			&event.Title,
			&event.Description,
			&event.EventType,
			&event.Address,
			&event.StartTime,
			&event.Organizer,
		); err != nil {
			return nil, err
		}

		events = append(events, event)
	}

	return events, rows.Err()
}

func (b *Bot) sendText(chatID int64, text string) {
	if strings.TrimSpace(text) == "" {
		text = "Сообщение не сформировано. Вернитесь в меню."
	}

	message := tgbotapi.NewMessage(chatID, text)
	message.DisableWebPagePreview = true

	b.send(message)
}

func cancelKeyboard() tgbotapi.ReplyKeyboardMarkup {
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Отмена"),
		),
	)

	keyboard.ResizeKeyboard = true
	keyboard.OneTimeKeyboard = true

	return keyboard
}

func (b *Bot) send(message tgbotapi.MessageConfig) {
	if _, err := b.api.Send(message); err != nil {
		log.Println("telegram send error:", err)
	}
}

func emptyFallback(value string, fallback string) string {
	value = strings.TrimSpace(value)

	if value == "" {
		return fallback
	}

	return value
}

func getFallbackEcoTip() string {
	tips := []string{
		"Поставьте дома отдельную коробку для макулатуры, батареек и пластиковых крышечек.",
		"Перед сдачей пластика ополосните упаковку и сожмите бутылки — так они займут меньше места.",
		"Не выбрасывайте батарейки в общий мусор: храните их отдельно и сдавайте в специальные контейнеры.",
		"Берите с собой шоппер или тканевую сумку, чтобы уменьшить количество одноразовых пакетов.",
		"Стекло можно перерабатывать многократно, но его важно сдавать отдельно от керамики и хрусталя.",
		"Покупайте товары в большой упаковке, если реально используете их полностью — так меньше отходов.",
		"Старую одежду можно сдать на переработку или передать на благотворительность.",
		"Электронику нельзя выбрасывать в обычный контейнер — ее лучше сдавать в пункты приема техники.",
	}

	index := int(math.Mod(float64(len(tips)*37), float64(len(tips))))

	return tips[index]
}

func (b *Bot) sendSyncHelp(chatID int64) {
	text := "🔗 Синхронизация сайта и Telegram\n\n" +
		"Чтобы сайт и бот использовали один аккаунт:\n\n" +
		"1️⃣ Откройте сайт\n" +
		"2️⃣ Посмотрите email своего аккаунта\n" +
		"3️⃣ Отправьте в бот:\n\n" +
		"/link your@email.com\n\n" +
		"Например:\n" +
		"/link test1@mail.ru\n\n" +
		"После синхронизации:\n" +
		"✅ переработка из Telegram появится на сайте\n" +
		"✅ переработка с сайта появится в боте\n" +
		"✅ статистика станет общей\n" +
		"✅ звание будет общим\n" +
		"✅ прогресс будет синхронизирован"

	b.sendText(chatID, text)
	b.sendMainMenu(chatID)
}
