package telegram

import "github.com/go-telegram/bot/models"

const (
	callbackChildTasks       = "menu:child_tasks"
	callbackChildCompletions = "menu:child_completions"
	callbackChildResults     = "menu:child_results"
	callbackParentTasks      = "menu:parent_tasks"
	callbackParentSeasons    = "menu:parent_seasons"
	callbackParentReview     = "menu:parent_review"
	callbackParentResults    = "menu:parent_results"
	callbackParentFamily     = "menu:parent_family"
	callbackRefresh          = "menu:refresh"
	callbackCancel           = "flow:cancel"
	callbackLogout           = "auth:logout"
)

func childMenu() *models.InlineKeyboardMarkup {
	return inlineKeyboard(
		buttonRow("Мои задания", callbackChildTasks),
		buttonRow("Мои выполнения", callbackChildCompletions),
		buttonRow("Мои результаты", callbackChildResults),
		buttonRow("Обновить", callbackRefresh),
		buttonRow("Выйти", callbackLogout),
	)
}

func parentMenu() *models.InlineKeyboardMarkup {
	return inlineKeyboard(
		buttonRow("Задания", callbackParentTasks),
		buttonRow("Сезоны", callbackParentSeasons),
		buttonRow("На проверку", callbackParentReview),
		buttonRow("Результаты", callbackParentResults),
		buttonRow("Семья", callbackParentFamily),
		buttonRow("Обновить", callbackRefresh),
		buttonRow("Выйти", callbackLogout),
	)
}

func cancelKeyboard() *models.InlineKeyboardMarkup {
	return inlineKeyboard(buttonRow("Отмена", callbackCancel))
}

func inlineKeyboard(rows ...[]models.InlineKeyboardButton) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func buttonRow(text string, data string) []models.InlineKeyboardButton {
	return []models.InlineKeyboardButton{{Text: text, CallbackData: data}}
}
