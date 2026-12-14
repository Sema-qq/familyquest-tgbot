package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	telegramapi "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"familyquest-tgbot/internal/familyquest"
	"familyquest-tgbot/internal/session"
)

const dateLayout = "2006-01-02"

type FamilyQuestClient interface {
	Login(ctx context.Context, request familyquest.LoginRequest) (familyquest.LoginResult, error)
	GetFamily(ctx context.Context, token string) (familyquest.Family, error)
	ListFamilyMembers(ctx context.Context, token string) ([]familyquest.FamilyMember, error)
	CreateFamilyMember(
		ctx context.Context,
		token string,
		request familyquest.CreateFamilyMemberRequest,
	) (familyquest.FamilyMember, error)
	ListTasks(ctx context.Context, token string) ([]familyquest.Task, error)
	CreateTask(ctx context.Context, token string, request familyquest.CreateTaskRequest) (familyquest.Task, error)
	ListSeasons(ctx context.Context, token string) ([]familyquest.Season, error)
	GetSeason(ctx context.Context, token string, seasonID string) (familyquest.SeasonDetail, error)
	CreateSeason(ctx context.Context, token string, request familyquest.CreateSeasonRequest) (familyquest.Season, error)
	AddSeasonTask(
		ctx context.Context,
		token string,
		seasonID string,
		request familyquest.AddSeasonTaskRequest,
	) (familyquest.SeasonTask, error)
	ActivateSeason(ctx context.Context, token string, seasonID string) (familyquest.Season, error)
	CompleteSeason(ctx context.Context, token string, seasonID string) (familyquest.Season, error)
	GetSeasonResults(ctx context.Context, token string, seasonID string) ([]familyquest.SeasonResult, error)
	ListCompletions(ctx context.Context, token string, seasonID string, status string) ([]familyquest.TaskCompletion, error)
	SubmitCompletion(
		ctx context.Context,
		token string,
		seasonTaskID string,
		request familyquest.SubmitRequest,
	) (familyquest.TaskCompletion, error)
	ApproveCompletion(ctx context.Context, token string, completionID string) (familyquest.TaskCompletion, error)
	RejectCompletion(
		ctx context.Context,
		token string,
		completionID string,
		request familyquest.RejectRequest,
	) (familyquest.TaskCompletion, error)
	GetWallet(ctx context.Context, token string) (familyquest.Wallet, error)
	ListShopProducts(ctx context.Context, token string) ([]familyquest.ShopProduct, error)
	CreateShopProduct(ctx context.Context, token string, request familyquest.CreateShopProductRequest) (familyquest.ShopProduct, error)
	CreatePurchase(ctx context.Context, token string, productID string) (familyquest.Purchase, error)
	ListPurchases(ctx context.Context, token string) ([]familyquest.Purchase, error)
	ProcessPurchase(ctx context.Context, token string, purchaseID string) (familyquest.Purchase, error)
	CompletePurchase(ctx context.Context, token string, purchaseID string) (familyquest.Purchase, error)
	CancelPurchase(ctx context.Context, token string, purchaseID string) (familyquest.Purchase, error)
}

type SessionStore interface {
	Get(userID int64) (session.Session, bool)
	Set(userID int64, value session.Session)
	Delete(userID int64)
}

type Controller struct {
	apiClient    FamilyQuestClient
	sessionStore SessionStore
}

func NewController(apiClient FamilyQuestClient, sessionStore SessionStore) *Controller {
	return &Controller{apiClient: apiClient, sessionStore: sessionStore}
}

func (c *Controller) Handle(ctx context.Context, bot *telegramapi.Bot, update *models.Update) {
	switch {
	case update.CallbackQuery != nil:
		c.handleCallback(ctx, bot, update.CallbackQuery)
	case update.Message != nil && update.Message.From != nil:
		c.handleMessage(ctx, bot, update.Message)
	}
}

func (c *Controller) handleMessage(ctx context.Context, bot *telegramapi.Bot, message *models.Message) {
	userID := message.From.ID
	chatID := message.Chat.ID
	text := strings.TrimSpace(message.Text)

	if text == "/start" || text == "/login" {
		c.startLogin(ctx, bot, chatID, userID)
		return
	}
	if text == "/logout" {
		c.sessionStore.Delete(userID)
		c.startLogin(ctx, bot, chatID, userID)
		return
	}
	if text == "/cancel" {
		current, ok := c.sessionStore.Get(userID)
		if !ok || !current.Authorized(time.Now()) {
			c.startLogin(ctx, bot, chatID, userID)
			return
		}
		current = current.ResetFlow()
		c.sessionStore.Set(userID, current)
		c.showMenu(ctx, bot, chatID, current)
		return
	}

	current, ok := c.sessionStore.Get(userID)
	if !ok {
		c.startLogin(ctx, bot, chatID, userID)
		return
	}

	switch current.Step {
	case session.StepLogin:
		if text == "" {
			c.send(ctx, bot, chatID, "Логин не может быть пустым.", nil)
			return
		}
		current.Login = text
		current.Step = session.StepPassword
		c.sessionStore.Set(userID, current)
		c.send(ctx, bot, chatID, "Введите пароль. Сообщение будет удалено после обработки.", nil)
	case session.StepPassword:
		c.deleteMessage(ctx, bot, chatID, message.ID)
		c.login(ctx, bot, chatID, userID, current, text)
	case session.StepSubmitComment:
		c.submitCompletion(ctx, bot, chatID, userID, current, text)
	case session.StepRejectionComment:
		c.rejectCompletion(ctx, bot, chatID, userID, current, text)
	case session.StepTaskTitle,
		session.StepTaskDescription,
		session.StepTaskPoints,
		session.StepSeasonTitle,
		session.StepSeasonStartsAt,
		session.StepSeasonEndsAt,
		session.StepScheduleDates,
		session.StepScheduleQuota,
		session.StepChildLogin,
		session.StepChildDisplayName,
		session.StepChildPassword,
		session.StepProductTitle,
		session.StepProductDescription,
		session.StepProductPrice:
		c.handleParentFlowMessage(ctx, bot, message, current)
	default:
		if !current.Authorized(time.Now()) {
			c.startLogin(ctx, bot, chatID, userID)
			return
		}
		c.showMenu(ctx, bot, chatID, current)
	}
}

func (c *Controller) handleCallback(ctx context.Context, bot *telegramapi.Bot, callback *models.CallbackQuery) {
	userID := callback.From.ID
	chatID := userID
	c.answerCallback(ctx, bot, callback.ID)

	current, ok := c.sessionStore.Get(userID)
	if !ok || !current.Authorized(time.Now()) {
		c.startLogin(ctx, bot, chatID, userID)
		return
	}
	if strings.HasPrefix(callback.Data, "menu:") {
		current = current.ResetFlow()
		c.sessionStore.Set(userID, current)
	}

	switch {
	case callback.Data == callbackLogout:
		c.sessionStore.Delete(userID)
		c.startLogin(ctx, bot, chatID, userID)
	case callback.Data == callbackRefresh:
		c.showMenu(ctx, bot, chatID, current)
	case callback.Data == callbackCancel:
		current = current.ResetFlow()
		c.sessionStore.Set(userID, current)
		c.showMenu(ctx, bot, chatID, current)
	case callback.Data == callbackSubmitWithoutComment:
		c.submitCompletion(ctx, bot, chatID, userID, current, "")
	case callback.Data == callbackChildTasks:
		if current.Role != familyquest.RoleChild {
			c.send(ctx, bot, chatID, "Это действие доступно только ребёнку.", nil)
			return
		}
		c.showChildTasks(ctx, bot, chatID, userID, current)
	case callback.Data == callbackChildCompletions:
		c.showChildCompletions(ctx, bot, chatID, userID, current)
	case callback.Data == callbackChildResults:
		c.showResultSeasonPicker(ctx, bot, chatID, userID, current)
	case callback.Data == callbackChildWallet:
		c.showWallet(ctx, bot, chatID, userID, current)
	case callback.Data == callbackChildShop:
		c.showChildShop(ctx, bot, chatID, userID, current)
	case callback.Data == callbackChildPurchases:
		c.showPurchases(ctx, bot, chatID, userID, current)
	case callback.Data == callbackParentTasks:
		c.showParentTasks(ctx, bot, chatID, userID, current)
	case callback.Data == callbackParentSeasons:
		c.showParentSeasons(ctx, bot, chatID, userID, current)
	case callback.Data == callbackParentReview:
		if current.Role != familyquest.RoleParent {
			c.send(ctx, bot, chatID, "Это действие доступно только родителю.", nil)
			return
		}
		c.showPendingCompletions(ctx, bot, chatID, userID, current)
	case callback.Data == callbackParentResults:
		c.showResultSeasonPicker(ctx, bot, chatID, userID, current)
	case callback.Data == callbackParentFamily:
		c.showFamily(ctx, bot, chatID, userID, current)
	case callback.Data == callbackParentShop:
		c.showParentShop(ctx, bot, chatID, userID, current)
	case callback.Data == callbackParentPurchases:
		c.showPurchases(ctx, bot, chatID, userID, current)
	case callback.Data == "task:create":
		c.startTaskCreation(ctx, bot, chatID, userID, current)
	case callback.Data == "season:create":
		c.startSeasonCreation(ctx, bot, chatID, userID, current)
	case callback.Data == "child:create":
		c.startChildCreation(ctx, bot, chatID, userID, current)
	case callback.Data == "task:confirm":
		c.confirmTaskCreation(ctx, bot, chatID, userID, current)
	case callback.Data == "season:confirm":
		c.confirmSeasonCreation(ctx, bot, chatID, userID, current)
	case callback.Data == "product:create":
		c.startProductCreation(ctx, bot, chatID, userID, current)
	case callback.Data == "product:confirm":
		c.confirmProductCreation(ctx, bot, chatID, userID, current)
	case strings.HasPrefix(callback.Data, "product:category:"):
		c.pickProductCategory(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "product:category:"))
	case strings.HasPrefix(callback.Data, "product:view:"):
		c.showShopProduct(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "product:view:"))
	case strings.HasPrefix(callback.Data, "purchase:create:"):
		c.createPurchase(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "purchase:create:"))
	case strings.HasPrefix(callback.Data, "purchase:process:"):
		c.processPurchase(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "purchase:process:"))
	case strings.HasPrefix(callback.Data, "purchase:complete:"):
		c.completePurchase(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "purchase:complete:"))
	case strings.HasPrefix(callback.Data, "purchase:cancel:"):
		c.cancelPurchase(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "purchase:cancel:"))
	case strings.HasPrefix(callback.Data, "season:view:"):
		c.showSeason(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "season:view:"))
	case strings.HasPrefix(callback.Data, "season:add:"):
		c.startSeasonTaskCreation(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "season:add:"))
	case strings.HasPrefix(callback.Data, "season:activate:"):
		c.activateSeason(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "season:activate:"))
	case strings.HasPrefix(callback.Data, "season:complete:"):
		c.completeSeason(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "season:complete:"))
	case strings.HasPrefix(callback.Data, "result:"):
		c.showSeasonResults(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "result:"))
	case strings.HasPrefix(callback.Data, "season_task:pick:"):
		c.pickSeasonTask(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "season_task:pick:"))
	case strings.HasPrefix(callback.Data, "season_task:mode:"):
		c.pickParticipationMode(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "season_task:mode:"))
	case strings.HasPrefix(callback.Data, "season_task:schedule:"):
		c.pickScheduleType(ctx, bot, chatID, userID, current, strings.TrimPrefix(callback.Data, "season_task:schedule:"))
	case callback.Data == "season_task:confirm":
		c.confirmSeasonTaskCreation(ctx, bot, chatID, userID, current)
	case strings.HasPrefix(callback.Data, "submit:"):
		c.prepareSubmit(ctx, bot, chatID, userID, current, callback.Data)
	case strings.HasPrefix(callback.Data, "approve:"):
		c.approveCompletion(ctx, bot, chatID, userID, current, callback.Data)
	case strings.HasPrefix(callback.Data, "reject:"):
		c.prepareRejection(ctx, bot, chatID, userID, current, callback.Data)
	default:
		c.send(ctx, bot, chatID, "Неизвестное действие. Обновите меню.", nil)
	}
}

func (c *Controller) startLogin(ctx context.Context, bot *telegramapi.Bot, chatID int64, userID int64) {
	c.sessionStore.Set(userID, session.Session{Step: session.StepLogin})
	c.send(ctx, bot, chatID, "Введите логин FamilyQuest.", nil)
}

func (c *Controller) login(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	password string,
) {
	if password == "" {
		c.send(ctx, bot, chatID, "Пароль не может быть пустым. Введите пароль ещё раз.", nil)
		return
	}

	result, err := c.apiClient.Login(ctx, familyquest.LoginRequest{Login: current.Login, Password: password})
	if err != nil {
		c.sessionStore.Set(userID, session.Session{Step: session.StepLogin})
		c.send(ctx, bot, chatID, "Не удалось войти: "+publicError(err)+"\nВведите логин ещё раз.", nil)
		return
	}

	family, err := c.apiClient.GetFamily(ctx, result.Token)
	if err != nil {
		c.sessionStore.Set(userID, session.Session{Step: session.StepLogin})
		c.send(ctx, bot, chatID, "Не удалось получить семью: "+publicError(err)+"\nВведите логин ещё раз.", nil)
		return
	}

	current = session.Session{
		Token:     result.Token,
		ExpiresAt: result.ExpiresAt,
		Role:      family.Role,
	}
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Вход выполнен. Семья: "+family.Name, nil)
	c.showMenu(ctx, bot, chatID, current)
}

func (c *Controller) showMenu(ctx context.Context, bot *telegramapi.Bot, chatID int64, current session.Session) {
	switch current.Role {
	case familyquest.RoleParent:
		c.send(ctx, bot, chatID, "Меню родителя", parentMenu())
	case familyquest.RoleChild:
		c.send(ctx, bot, chatID, "Меню ребёнка", childMenu())
	default:
		c.send(ctx, bot, chatID, "Неизвестная роль пользователя.", nil)
	}
}

func (c *Controller) showChildTasks(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	season, ok := c.activeSeason(ctx, bot, chatID, userID, current)
	if !ok {
		return
	}

	detail, err := c.apiClient.GetSeason(ctx, current.Token, season.ID)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}

	today := time.Now().Format(dateLayout)
	if today < detail.StartsAt || today > detail.EndsAt {
		c.send(ctx, bot, chatID, "Активный сезон сейчас находится вне периода выполнения заданий.", childMenu())
		return
	}

	found := false
	for _, task := range detail.Tasks {
		performedOn, available := availableDate(task, today)
		if !available {
			continue
		}
		found = true
		text := fmt.Sprintf("%s\nБаллы: %d\nДата выполнения: %s", task.Title, task.Points, performedOn)
		if task.Description != "" {
			text += "\n" + task.Description
		}
		data := "submit:" + task.ID + ":" + performedOn
		c.send(ctx, bot, chatID, text, inlineKeyboard(buttonRow("Отметить выполнение", data)))
	}

	if !found {
		c.send(ctx, bot, chatID, "Сейчас нет доступных заданий для выполнения.", childMenu())
	}
}

func (c *Controller) prepareSubmit(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	data string,
) {
	if current.Role != familyquest.RoleChild {
		c.send(ctx, bot, chatID, "Это действие доступно только ребёнку.", nil)
		return
	}
	parts := strings.Split(data, ":")
	if len(parts) != 3 {
		c.send(ctx, bot, chatID, "Некорректное задание. Обновите список.", nil)
		return
	}

	current.Step = session.StepSubmitComment
	current.PendingID = parts[1]
	current.PendingDate = parts[2]
	c.sessionStore.Set(userID, current)
	c.send(
		ctx,
		bot,
		chatID,
		"Напишите комментарий к выполнению или отправьте без комментария.",
		inlineKeyboard(
			buttonRow("Отправить без комментария", callbackSubmitWithoutComment),
			buttonRow("Отмена", callbackCancel),
		),
	)
}

func (c *Controller) submitCompletion(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	comment string,
) {
	if comment == "-" {
		comment = ""
	}
	_, err := c.apiClient.SubmitCompletion(ctx, current.Token, current.PendingID, familyquest.SubmitRequest{
		PerformedOn: current.PendingDate,
		Comment:     comment,
	})
	if err != nil {
		current.Step = session.StepNone
		current.PendingID = ""
		current.PendingDate = ""
		c.sessionStore.Set(userID, current)
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}

	current.Step = session.StepNone
	current.PendingID = ""
	current.PendingDate = ""
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Выполнение отправлено родителям на проверку.", childMenu())
}

func (c *Controller) showPendingCompletions(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	season, ok := c.activeSeason(ctx, bot, chatID, userID, current)
	if !ok {
		return
	}

	items, err := c.apiClient.ListCompletions(ctx, current.Token, season.ID, "submitted")
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	if len(items) == 0 {
		c.send(ctx, bot, chatID, "Нет выполнений, ожидающих проверки.", parentMenu())
		return
	}

	for _, item := range items {
		text := fmt.Sprintf(
			"%s\n%s\nДата: %s\nБаллы: %d",
			item.DisplayName,
			item.TaskTitle,
			item.PerformedOn,
			item.Points,
		)
		if item.ChildComment != "" {
			text += "\nКомментарий: " + item.ChildComment
		}
		keyboard := inlineKeyboard(
			buttonRow("Подтвердить", "approve:"+item.ID),
			buttonRow("Отклонить", "reject:"+item.ID),
		)
		c.send(ctx, bot, chatID, text, keyboard)
	}
}

func (c *Controller) approveCompletion(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	data string,
) {
	if current.Role != familyquest.RoleParent {
		c.send(ctx, bot, chatID, "Это действие доступно только родителю.", nil)
		return
	}
	id := strings.TrimPrefix(data, "approve:")
	if id == "" {
		c.send(ctx, bot, chatID, "Некорректное выполнение. Обновите список.", nil)
		return
	}

	_, err := c.apiClient.ApproveCompletion(ctx, current.Token, id)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	c.send(ctx, bot, chatID, "Выполнение подтверждено.", parentMenu())
}

func (c *Controller) prepareRejection(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	data string,
) {
	if current.Role != familyquest.RoleParent {
		c.send(ctx, bot, chatID, "Это действие доступно только родителю.", nil)
		return
	}
	id := strings.TrimPrefix(data, "reject:")
	if id == "" {
		c.send(ctx, bot, chatID, "Некорректное выполнение. Обновите список.", nil)
		return
	}

	current.Step = session.StepRejectionComment
	current.PendingID = id
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Напишите причину отклонения.", nil)
}

func (c *Controller) rejectCompletion(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	comment string,
) {
	if comment == "" {
		c.send(ctx, bot, chatID, "Причина отклонения не может быть пустой.", nil)
		return
	}
	_, err := c.apiClient.RejectCompletion(ctx, current.Token, current.PendingID, familyquest.RejectRequest{Comment: comment})
	if err != nil {
		current.Step = session.StepNone
		current.PendingID = ""
		c.sessionStore.Set(userID, current)
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}

	current.Step = session.StepNone
	current.PendingID = ""
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Выполнение отклонено.", parentMenu())
}

func (c *Controller) activeSeason(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) (familyquest.Season, bool) {
	seasons, err := c.apiClient.ListSeasons(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return familyquest.Season{}, false
	}
	for _, item := range seasons {
		if item.Status == "active" {
			return item, true
		}
	}

	c.send(ctx, bot, chatID, "В семье нет активного сезона.", nil)
	return familyquest.Season{}, false
}

func (c *Controller) handleAPIError(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	err error,
) {
	if familyquest.IsUnauthorized(err) {
		c.sessionStore.Delete(userID)
		c.send(ctx, bot, chatID, "Сессия истекла. Войдите снова.", nil)
		c.startLogin(ctx, bot, chatID, userID)
		return
	}
	c.send(ctx, bot, chatID, "Ошибка FamilyQuest: "+publicError(err), nil)
}

func (c *Controller) send(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	text string,
	replyMarkup models.ReplyMarkup,
) {
	_, err := bot.SendMessage(ctx, &telegramapi.SendMessageParams{
		ChatID:      chatID,
		Text:        text,
		ReplyMarkup: replyMarkup,
	})
	if err != nil {
		slog.Error("can't send telegram message", slog.Int64("chat_id", chatID), slog.Any("error", err))
	}
}

func (c *Controller) deleteMessage(ctx context.Context, bot *telegramapi.Bot, chatID int64, messageID int) {
	if _, err := bot.DeleteMessage(ctx, &telegramapi.DeleteMessageParams{ChatID: chatID, MessageID: messageID}); err != nil {
		slog.Warn("can't delete password message", slog.Int64("chat_id", chatID), slog.Any("error", err))
	}
}

func (c *Controller) answerCallback(ctx context.Context, bot *telegramapi.Bot, callbackID string) {
	if _, err := bot.AnswerCallbackQuery(ctx, &telegramapi.AnswerCallbackQueryParams{CallbackQueryID: callbackID}); err != nil {
		slog.Warn("can't answer callback query", slog.Any("error", err))
	}
}

func availableDate(task familyquest.SeasonTask, today string) (string, bool) {
	for _, slot := range task.Slots {
		if slot.AvailableFrom > today {
			continue
		}
		blocked := false
		for _, completion := range slot.Completions {
			if completion.Status == "submitted" || completion.Status == "approved" {
				blocked = true
				break
			}
		}
		if blocked {
			continue
		}

		performedOn := today
		if slot.AvailableUntil < performedOn {
			performedOn = slot.AvailableUntil
		}
		return performedOn, true
	}
	return "", false
}

func publicError(err error) string {
	if err == nil || strings.TrimSpace(err.Error()) == "" {
		return "неизвестная ошибка"
	}
	return err.Error()
}
