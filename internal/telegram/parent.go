package telegram

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	telegramapi "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"familyquest-tgbot/internal/familyquest"
	"familyquest-tgbot/internal/session"
)

func (c *Controller) showParentTasks(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	tasks, err := c.apiClient.ListTasks(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}

	var text strings.Builder
	text.WriteString("Задания семьи")
	if len(tasks) == 0 {
		text.WriteString("\n\nЗаданий пока нет.")
	}
	for i, task := range tasks {
		fmt.Fprintf(&text, "\n\n%d. %s — %d баллов", i+1, task.Title, task.Points)
		if task.Description != "" {
			text.WriteString("\n" + task.Description)
		}
	}

	c.send(ctx, bot, chatID, text.String(), inlineKeyboard(
		buttonRow("Создать задание", "task:create"),
		buttonRow("Назад", callbackRefresh),
	))
}

func (c *Controller) startTaskCreation(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	current = current.ResetFlow()
	current.Step = session.StepTaskTitle
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Введите название задания.", cancelKeyboard())
}

func (c *Controller) showParentSeasons(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	seasons, err := c.apiClient.ListSeasons(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}

	rows := make([][]models.InlineKeyboardButton, 0, len(seasons)+2)
	for _, item := range seasons {
		label := fmt.Sprintf("%s [%s]", item.Title, seasonStatusLabel(item.Status))
		rows = append(rows, buttonRow(label, "season:view:"+item.ID))
	}
	rows = append(rows, buttonRow("Создать сезон", "season:create"))
	rows = append(rows, buttonRow("Назад", callbackRefresh))

	text := "Сезоны семьи"
	if len(seasons) == 0 {
		text += "\n\nСезонов пока нет."
	}
	c.send(ctx, bot, chatID, text, inlineKeyboard(rows...))
}

func (c *Controller) startSeasonCreation(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	current = current.ResetFlow()
	current.Step = session.StepSeasonTitle
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Введите название сезона.", cancelKeyboard())
}

func (c *Controller) showSeason(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	seasonID string,
) {
	detail, err := c.apiClient.GetSeason(ctx, current.Token, seasonID)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}

	var text strings.Builder
	fmt.Fprintf(
		&text,
		"%s\n%s — %s\nСтатус: %s",
		detail.Title,
		detail.StartsAt,
		detail.EndsAt,
		seasonStatusLabel(detail.Status),
	)
	if len(detail.Tasks) == 0 {
		text.WriteString("\n\nЗаданий нет.")
	}
	for i, task := range detail.Tasks {
		fmt.Fprintf(
			&text,
			"\n\n%d. %s — %d баллов\nРежим: %s, выполнений: %d",
			i+1,
			task.Title,
			task.Points,
			participationModeLabel(task.ParticipationMode),
			len(task.Slots),
		)
	}

	rows := make([][]models.InlineKeyboardButton, 0, 4)
	if current.Role == familyquest.RoleParent && detail.Status == "draft" {
		rows = append(rows, buttonRow("Добавить задание", "season:add:"+detail.ID))
		rows = append(rows, buttonRow("Активировать", "season:activate:"+detail.ID))
	}
	if current.Role == familyquest.RoleParent && detail.Status == "active" {
		rows = append(rows, buttonRow("Завершить", "season:complete:"+detail.ID))
	}
	rows = append(rows, buttonRow("Результаты", "result:"+detail.ID))
	rows = append(rows, buttonRow("Назад", callbackParentSeasons))
	c.send(ctx, bot, chatID, text.String(), inlineKeyboard(rows...))
}

func (c *Controller) startSeasonTaskCreation(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	seasonID string,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	detail, err := c.apiClient.GetSeason(ctx, current.Token, seasonID)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	if detail.Status != "draft" {
		c.send(ctx, bot, chatID, "Добавлять задания можно только в черновик сезона.", parentMenu())
		return
	}
	tasks, err := c.apiClient.ListTasks(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}

	used := make(map[string]struct{}, len(detail.Tasks))
	for _, item := range detail.Tasks {
		used[item.TaskID] = struct{}{}
	}
	rows := make([][]models.InlineKeyboardButton, 0, len(tasks)+1)
	for _, item := range tasks {
		if _, ok := used[item.ID]; ok {
			continue
		}
		rows = append(rows, buttonRow(
			fmt.Sprintf("%s — %d баллов", item.Title, item.Points),
			"season_task:pick:"+item.ID,
		))
	}
	if len(rows) == 0 {
		c.send(ctx, bot, chatID, "Нет свободных базовых заданий. Сначала создайте новое задание.", parentMenu())
		return
	}

	current = current.ResetFlow()
	current.SeasonTaskDraft.SeasonID = seasonID
	c.sessionStore.Set(userID, current)
	rows = append(rows, buttonRow("Отмена", callbackCancel))
	c.send(ctx, bot, chatID, "Выберите задание для сезона.", inlineKeyboard(rows...))
}

func (c *Controller) pickSeasonTask(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	taskID string,
) {
	if current.SeasonTaskDraft.SeasonID == "" {
		c.send(ctx, bot, chatID, "Сценарий добавления задания устарел. Откройте сезон заново.", parentMenu())
		return
	}
	current.SeasonTaskDraft.TaskID = taskID
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Кто должен выполнять задание?", inlineKeyboard(
		buttonRow("Каждый ребёнок", "season_task:mode:each_child"),
		buttonRow("Одно выполнение на всех", "season_task:mode:shared"),
		buttonRow("Отмена", callbackCancel),
	))
}

func (c *Controller) pickParticipationMode(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	mode string,
) {
	if mode != "each_child" && mode != "shared" {
		c.send(ctx, bot, chatID, "Неизвестный режим участия.", parentMenu())
		return
	}
	current.SeasonTaskDraft.ParticipationMode = mode
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Выберите расписание.", inlineKeyboard(
		buttonRow("Каждый день сезона", "season_task:schedule:daily"),
		buttonRow("Конкретные даты", "season_task:schedule:dates"),
		buttonRow("Количество за сезон", "season_task:schedule:quota"),
		buttonRow("Отмена", callbackCancel),
	))
}

func (c *Controller) pickScheduleType(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	scheduleType string,
) {
	current.SeasonTaskDraft.ScheduleType = scheduleType
	switch scheduleType {
	case "daily":
		current.Step = session.StepNone
		c.sessionStore.Set(userID, current)
		c.showSeasonTaskConfirmation(ctx, bot, chatID, current)
	case "dates":
		current.Step = session.StepScheduleDates
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите даты через запятую, например: 01.12.2026, 03.12.2026", cancelKeyboard())
	case "quota":
		current.Step = session.StepScheduleQuota
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите количество выполнений за сезон от 1 до 100.", cancelKeyboard())
	default:
		c.send(ctx, bot, chatID, "Неизвестный тип расписания.", parentMenu())
	}
}

func (c *Controller) confirmSeasonTaskCreation(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	draft := current.SeasonTaskDraft
	_, err := c.apiClient.AddSeasonTask(ctx, current.Token, draft.SeasonID, familyquest.AddSeasonTaskRequest{
		TaskID:            draft.TaskID,
		ParticipationMode: draft.ParticipationMode,
		Schedule: familyquest.SeasonSchedule{
			Type:  draft.ScheduleType,
			Dates: draft.Dates,
			Count: draft.Count,
		},
	})
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}

	current = current.ResetFlow()
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Задание добавлено в сезон.", nil)
	c.showSeason(ctx, bot, chatID, userID, current, draft.SeasonID)
}

func (c *Controller) activateSeason(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	seasonID string,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	if _, err := c.apiClient.ActivateSeason(ctx, current.Token, seasonID); err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	c.send(ctx, bot, chatID, "Сезон активирован.", nil)
	c.showSeason(ctx, bot, chatID, userID, current, seasonID)
}

func (c *Controller) completeSeason(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	seasonID string,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	if _, err := c.apiClient.CompleteSeason(ctx, current.Token, seasonID); err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	c.send(ctx, bot, chatID, "Сезон завершён.", nil)
	c.showSeason(ctx, bot, chatID, userID, current, seasonID)
}

func (c *Controller) showFamily(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	family, err := c.apiClient.GetFamily(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	members, err := c.apiClient.ListFamilyMembers(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}

	var text strings.Builder
	fmt.Fprintf(&text, "%s\nЧасовой пояс: %s", family.Name, family.Timezone)
	for _, member := range members {
		fmt.Fprintf(&text, "\n\n%s\n%s — %s", member.DisplayName, member.Login, roleLabel(member.Role))
	}
	c.send(ctx, bot, chatID, text.String(), inlineKeyboard(
		buttonRow("Добавить ребёнка", "child:create"),
		buttonRow("Назад", callbackRefresh),
	))
}

func (c *Controller) startChildCreation(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	current = current.ResetFlow()
	current.Step = session.StepChildLogin
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Введите логин ребёнка.", cancelKeyboard())
}

func (c *Controller) handleParentFlowMessage(
	ctx context.Context,
	bot *telegramapi.Bot,
	message *models.Message,
	current session.Session,
) {
	userID := message.From.ID
	chatID := message.Chat.ID
	text := strings.TrimSpace(message.Text)
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}

	switch current.Step {
	case session.StepTaskTitle:
		if text == "" {
			c.send(ctx, bot, chatID, "Название не может быть пустым.", cancelKeyboard())
			return
		}
		current.TaskDraft.Title = text
		current.Step = session.StepTaskDescription
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите описание или отправьте - без описания.", cancelKeyboard())
	case session.StepTaskDescription:
		if text == "-" {
			text = ""
		}
		current.TaskDraft.Description = text
		current.Step = session.StepTaskPoints
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите количество баллов больше нуля.", cancelKeyboard())
	case session.StepTaskPoints:
		points, err := strconv.ParseInt(text, 10, 64)
		if err != nil || points <= 0 {
			c.send(ctx, bot, chatID, "Баллы должны быть целым числом больше нуля.", cancelKeyboard())
			return
		}
		current.TaskDraft.Points = points
		current.Step = session.StepNone
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, formatTaskDraft(current.TaskDraft), inlineKeyboard(
			buttonRow("Создать", "task:confirm"),
			buttonRow("Отмена", callbackCancel),
		))
	case session.StepSeasonTitle:
		if text == "" {
			c.send(ctx, bot, chatID, "Название не может быть пустым.", cancelKeyboard())
			return
		}
		current.SeasonDraft.Title = text
		current.Step = session.StepSeasonStartsAt
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите дату начала, например 01.12.2026.", cancelKeyboard())
	case session.StepSeasonStartsAt:
		date, err := parseDate(text)
		if err != nil {
			c.send(ctx, bot, chatID, "Введите дату в формате ДД.ММ.ГГГГ или ГГГГ-ММ-ДД.", cancelKeyboard())
			return
		}
		current.SeasonDraft.StartsAt = date
		current.Step = session.StepSeasonEndsAt
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите дату окончания сезона.", cancelKeyboard())
	case session.StepSeasonEndsAt:
		date, err := parseDate(text)
		if err != nil {
			c.send(ctx, bot, chatID, "Введите дату в формате ДД.ММ.ГГГГ или ГГГГ-ММ-ДД.", cancelKeyboard())
			return
		}
		if date <= current.SeasonDraft.StartsAt {
			c.send(ctx, bot, chatID, "Дата окончания должна быть позже даты начала.", cancelKeyboard())
			return
		}
		current.SeasonDraft.EndsAt = date
		current.Step = session.StepNone
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, formatSeasonDraft(current.SeasonDraft), inlineKeyboard(
			buttonRow("Создать", "season:confirm"),
			buttonRow("Отмена", callbackCancel),
		))
	case session.StepScheduleDates:
		dates, err := parseDates(text)
		if err != nil {
			c.send(ctx, bot, chatID, "Введите корректные даты через запятую.", cancelKeyboard())
			return
		}
		current.SeasonTaskDraft.Dates = dates
		current.Step = session.StepNone
		c.sessionStore.Set(userID, current)
		c.showSeasonTaskConfirmation(ctx, bot, chatID, current)
	case session.StepScheduleQuota:
		count, err := strconv.ParseInt(text, 10, 64)
		if err != nil || count < 1 || count > 100 {
			c.send(ctx, bot, chatID, "Количество должно быть целым числом от 1 до 100.", cancelKeyboard())
			return
		}
		current.SeasonTaskDraft.Count = count
		current.Step = session.StepNone
		c.sessionStore.Set(userID, current)
		c.showSeasonTaskConfirmation(ctx, bot, chatID, current)
	case session.StepChildLogin:
		if text == "" {
			c.send(ctx, bot, chatID, "Логин не может быть пустым.", cancelKeyboard())
			return
		}
		current.ChildDraft.Login = text
		current.Step = session.StepChildDisplayName
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите имя ребёнка.", cancelKeyboard())
	case session.StepChildDisplayName:
		if text == "" {
			c.send(ctx, bot, chatID, "Имя не может быть пустым.", cancelKeyboard())
			return
		}
		current.ChildDraft.DisplayName = text
		current.Step = session.StepChildPassword
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите пароль ребёнка. Сообщение будет удалено после обработки.", cancelKeyboard())
	case session.StepChildPassword:
		c.deleteMessage(ctx, bot, chatID, message.ID)
		if text == "" {
			c.send(ctx, bot, chatID, "Пароль не может быть пустым.", cancelKeyboard())
			return
		}
		member, err := c.apiClient.CreateFamilyMember(ctx, current.Token, familyquest.CreateFamilyMemberRequest{
			Login:       current.ChildDraft.Login,
			DisplayName: current.ChildDraft.DisplayName,
			Password:    text,
		})
		if err != nil {
			c.handleAPIError(ctx, bot, chatID, userID, err)
			return
		}
		current = current.ResetFlow()
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Ребёнок "+member.DisplayName+" добавлен.", parentMenu())
	case session.StepProductTitle:
		if text == "" {
			c.send(ctx, bot, chatID, "Название не может быть пустым.", cancelKeyboard())
			return
		}
		current.ProductDraft.Title = text
		current.Step = session.StepProductDescription
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите описание или отправьте - без описания.", cancelKeyboard())
	case session.StepProductDescription:
		if text == "-" {
			text = ""
		}
		current.ProductDraft.Description = text
		current.Step = session.StepNone
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Выберите категорию товара.", inlineKeyboard(
			buttonRow("Игры", "product:category:games"),
			buttonRow("Деньги", "product:category:money"),
			buttonRow("Отмена", callbackCancel),
		))
	case session.StepProductPrice:
		price, err := strconv.ParseInt(text, 10, 64)
		if err != nil || price <= 0 {
			c.send(ctx, bot, chatID, "Стоимость должна быть целым числом больше нуля.", cancelKeyboard())
			return
		}
		current.ProductDraft.Price = price
		current.Step = session.StepNone
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, formatProductDraft(current.ProductDraft), inlineKeyboard(
			buttonRow("Создать", "product:confirm"),
			buttonRow("Отмена", callbackCancel),
		))
	}
}

func (c *Controller) confirmTaskCreation(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	draft := current.TaskDraft
	if draft.Title == "" || draft.Points <= 0 {
		c.send(ctx, bot, chatID, "Данные задания устарели. Начните создание заново.", parentMenu())
		return
	}
	created, err := c.apiClient.CreateTask(ctx, current.Token, familyquest.CreateTaskRequest{
		Title: draft.Title, Description: draft.Description, Points: draft.Points,
	})
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	current = current.ResetFlow()
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, fmt.Sprintf("Задание «%s» создано.", created.Title), parentMenu())
}

func (c *Controller) confirmSeasonCreation(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	draft := current.SeasonDraft
	if draft.Title == "" || draft.StartsAt == "" || draft.EndsAt == "" {
		c.send(ctx, bot, chatID, "Данные сезона устарели. Начните создание заново.", parentMenu())
		return
	}
	created, err := c.apiClient.CreateSeason(ctx, current.Token, familyquest.CreateSeasonRequest{
		Title: draft.Title, StartsAt: draft.StartsAt, EndsAt: draft.EndsAt,
	})
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	current = current.ResetFlow()
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Сезон создан как черновик.", nil)
	c.showSeason(ctx, bot, chatID, userID, current, created.ID)
}

func (c *Controller) showSeasonTaskConfirmation(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	current session.Session,
) {
	draft := current.SeasonTaskDraft
	text := "Добавить задание в сезон?\nРежим: " + participationModeLabel(draft.ParticipationMode)
	if draft.ScheduleType == "daily" {
		text += "\nРасписание: каждый день сезона"
	} else if draft.ScheduleType == "dates" {
		text += "\nДаты: " + strings.Join(draft.Dates, ", ")
	} else {
		text += fmt.Sprintf("\nКоличество выполнений: %d", draft.Count)
	}
	c.send(ctx, bot, chatID, text, inlineKeyboard(
		buttonRow("Добавить", "season_task:confirm"),
		buttonRow("Отмена", callbackCancel),
	))
}

func (c *Controller) requireParent(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	current session.Session,
) bool {
	if current.Role == familyquest.RoleParent {
		return true
	}
	c.send(ctx, bot, chatID, "Это действие доступно только родителю.", childMenu())
	return false
}

func parseDate(value string) (string, error) {
	for _, layout := range []string{dateLayout, "02.01.2006"} {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed.Format(dateLayout), nil
		}
	}
	return "", fmt.Errorf("invalid date")
}

func parseDates(value string) ([]string, error) {
	parts := strings.Split(value, ",")
	if len(parts) == 0 {
		return nil, fmt.Errorf("dates are empty")
	}
	seen := make(map[string]struct{}, len(parts))
	dates := make([]string, 0, len(parts))
	for _, part := range parts {
		date, err := parseDate(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		if _, ok := seen[date]; ok {
			return nil, fmt.Errorf("duplicate date")
		}
		seen[date] = struct{}{}
		dates = append(dates, date)
	}
	sort.Strings(dates)
	return dates, nil
}

func formatTaskDraft(draft session.TaskDraft) string {
	return fmt.Sprintf(
		"Создать задание?\nНазвание: %s\nОписание: %s\nБаллы: %d",
		draft.Title,
		valueOrDash(draft.Description),
		draft.Points,
	)
}

func formatSeasonDraft(draft session.SeasonDraft) string {
	return fmt.Sprintf(
		"Создать сезон?\nНазвание: %s\nПериод: %s — %s",
		draft.Title,
		draft.StartsAt,
		draft.EndsAt,
	)
}

func formatProductDraft(draft session.ProductDraft) string {
	return fmt.Sprintf(
		"Создать товар?\nНазвание: %s\nОписание: %s\nКатегория: %s\nСтоимость: %d баллов",
		draft.Title,
		valueOrDash(draft.Description),
		draft.Category,
		draft.Price,
	)
}

func valueOrDash(value string) string {
	if value == "" {
		return "—"
	}
	return value
}

func seasonStatusLabel(status string) string {
	switch status {
	case "draft":
		return "черновик"
	case "active":
		return "активен"
	case "completed":
		return "завершён"
	default:
		return status
	}
}

func participationModeLabel(mode string) string {
	if mode == "shared" {
		return "одно выполнение на всех"
	}
	return "каждый ребёнок"
}

func roleLabel(role string) string {
	if role == familyquest.RoleParent {
		return "родитель"
	}
	return "ребёнок"
}
