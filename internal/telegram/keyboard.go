package telegram

import "github.com/go-telegram/bot/models"

const (
	callbackChildTasks           = "menu:child_tasks"
	callbackChildCompletions     = "menu:child_completions"
	callbackChildResults         = "menu:child_results"
	callbackChildWallet          = "menu:child_wallet"
	callbackChildShop            = "menu:child_shop"
	callbackChildPurchases       = "menu:child_purchases"
	callbackParentTasks          = "menu:parent_tasks"
	callbackParentSeasons        = "menu:parent_seasons"
	callbackParentReview         = "menu:parent_review"
	callbackParentResults        = "menu:parent_results"
	callbackParentFamily         = "menu:parent_family"
	callbackParentShop           = "menu:parent_shop"
	callbackParentPurchases      = "menu:parent_purchases"
	callbackRefresh              = "menu:refresh"
	callbackCancel               = "flow:cancel"
	callbackSubmitWithoutComment = "completion:submit_without_comment"
	callbackLogout               = "auth:logout"
)

func childMenu() *models.InlineKeyboardMarkup {
	return inlineKeyboard(
		buttonRow("Мои задания", callbackChildTasks),
		buttonRow("Мои выполнения", callbackChildCompletions),
		buttonRow("Мои результаты", callbackChildResults),
		buttonRow("Кошелёк", callbackChildWallet),
		buttonRow("Магазин", callbackChildShop),
		buttonRow("Мои покупки", callbackChildPurchases),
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
		buttonRow("Магазин", callbackParentShop),
		buttonRow("Покупки", callbackParentPurchases),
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
