package telegram

import (
	"context"
	"fmt"
	"strings"

	telegramapi "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"familyquest-tgbot/internal/familyquest"
	"familyquest-tgbot/internal/session"
)

func (c *Controller) showChildCompletions(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	if current.Role != familyquest.RoleChild {
		c.send(ctx, bot, chatID, "Это действие доступно только ребёнку.", parentMenu())
		return
	}
	season, ok := c.activeSeason(ctx, bot, chatID, userID, current)
	if !ok {
		return
	}
	items, err := c.apiClient.ListCompletions(ctx, current.Token, season.ID, "")
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	if len(items) == 0 {
		c.send(ctx, bot, chatID, "В текущем сезоне выполнений пока нет.", childMenu())
		return
	}

	var text strings.Builder
	text.WriteString("Мои выполнения: " + season.Title)
	for _, item := range items {
		fmt.Fprintf(
			&text,
			"\n\n%s\nДата: %s\nСтатус: %s",
			item.TaskTitle,
			item.PerformedOn,
			completionStatusLabel(item.Status),
		)
		if item.ParentComment != "" {
			text.WriteString("\nКомментарий родителя: " + item.ParentComment)
		}
	}
	c.send(ctx, bot, chatID, text.String(), childMenu())
}

func (c *Controller) showResultSeasonPicker(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
) {
	seasons, err := c.apiClient.ListSeasons(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	if len(seasons) == 0 {
		c.send(ctx, bot, chatID, "Сезонов пока нет.", menuForRole(current.Role))
		return
	}

	rows := make([][]models.InlineKeyboardButton, 0, len(seasons)+1)
	for _, item := range seasons {
		rows = append(rows, buttonRow(
			fmt.Sprintf("%s [%s]", item.Title, seasonStatusLabel(item.Status)),
			"result:"+item.ID,
		))
	}
	rows = append(rows, buttonRow("Назад", callbackRefresh))
	c.send(ctx, bot, chatID, "Выберите сезон.", inlineKeyboard(rows...))
}

func (c *Controller) showSeasonResults(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	seasonID string,
) {
	results, err := c.apiClient.GetSeasonResults(ctx, current.Token, seasonID)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	if len(results) == 0 {
		c.send(ctx, bot, chatID, "Для этого сезона результатов пока нет.", menuForRole(current.Role))
		return
	}

	var text strings.Builder
	text.WriteString("Результаты сезона")
	for _, item := range results {
		fmt.Fprintf(
			&text,
			"\n\n%s\nПодтверждено: %d\nБаллы: %d",
			item.DisplayName,
			item.ApprovedCount,
			item.Points,
		)
	}
	c.send(ctx, bot, chatID, text.String(), menuForRole(current.Role))
}

func menuForRole(role string) *models.InlineKeyboardMarkup {
	if role == familyquest.RoleParent {
		return parentMenu()
	}
	return childMenu()
}

func completionStatusLabel(status string) string {
	switch status {
	case "submitted":
		return "ожидает проверки"
	case "approved":
		return "подтверждено"
	case "rejected":
		return "отклонено"
	default:
		return status
	}
}
