package telegram

import "github.com/go-telegram/bot/models"

const (
	callbackChildTasks   = "menu:child_tasks"
	callbackParentReview = "menu:parent_review"
	callbackRefresh      = "menu:refresh"
	callbackLogout       = "auth:logout"
)

func childMenu() *models.InlineKeyboardMarkup {
	return inlineKeyboard(
		buttonRow("Мои задания", callbackChildTasks),
		buttonRow("Обновить", callbackRefresh),
		buttonRow("Выйти", callbackLogout),
	)
}

func parentMenu() *models.InlineKeyboardMarkup {
	return inlineKeyboard(
		buttonRow("На проверку", callbackParentReview),
		buttonRow("Обновить", callbackRefresh),
		buttonRow("Выйти", callbackLogout),
	)
}

func inlineKeyboard(rows ...[]models.InlineKeyboardButton) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func buttonRow(text string, data string) []models.InlineKeyboardButton {
	return []models.InlineKeyboardButton{{Text: text, CallbackData: data}}
}
