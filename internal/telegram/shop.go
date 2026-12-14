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

func (c *Controller) showWallet(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session) {
	if current.Role != familyquest.RoleChild {
		c.send(ctx, bot, chatID, "Кошелёк доступен только ребёнку.", parentMenu())
		return
	}
	wallet, err := c.apiClient.GetWallet(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	c.send(ctx, bot, chatID, fmt.Sprintf(
		"Кошелёк\nБаланс: %d\nЗаморожено: %d\nДоступно: %d",
		wallet.Balance, wallet.ReservedBalance, wallet.AvailableBalance,
	), childMenu())
}

func (c *Controller) showChildShop(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session) {
	if current.Role != familyquest.RoleChild {
		c.send(ctx, bot, chatID, "Покупки доступны только ребёнку.", parentMenu())
		return
	}
	wallet, err := c.apiClient.GetWallet(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	products, err := c.apiClient.ListShopProducts(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	rows := make([][]models.InlineKeyboardButton, 0, len(products)+1)
	for _, product := range products {
		rows = append(rows, buttonRow(fmt.Sprintf("%s — %d", product.Title, product.Price), "product:view:"+product.ID))
	}
	rows = append(rows, buttonRow("Назад", callbackRefresh))
	text := fmt.Sprintf("Магазин\nДоступно: %d баллов", wallet.AvailableBalance)
	if len(products) == 0 {
		text += "\n\nТоваров пока нет."
	}
	c.send(ctx, bot, chatID, text, inlineKeyboard(rows...))
}

func (c *Controller) showShopProduct(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session, productID string) {
	if current.Role != familyquest.RoleChild {
		c.send(ctx, bot, chatID, "Покупки доступны только ребёнку.", parentMenu())
		return
	}
	products, err := c.apiClient.ListShopProducts(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	for _, product := range products {
		if product.ID != productID {
			continue
		}
		text := fmt.Sprintf("%s\nСтоимость: %d баллов\nКатегория: %s", product.Title, product.Price, product.Category)
		if product.Description != "" {
			text += "\n\n" + product.Description
		}
		c.send(ctx, bot, chatID, text, inlineKeyboard(
			buttonRow("Купить", "purchase:create:"+product.ID),
			buttonRow("Назад", callbackChildShop),
		))
		return
	}
	c.send(ctx, bot, chatID, "Товар больше недоступен.", childMenu())
}

func (c *Controller) showParentShop(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	products, err := c.apiClient.ListShopProducts(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	var text strings.Builder
	text.WriteString("Товары магазина")
	for _, product := range products {
		fmt.Fprintf(&text, "\n\n%s — %d баллов\nКатегория: %s", product.Title, product.Price, product.Category)
		if product.Description != "" {
			text.WriteString("\n" + product.Description)
		}
	}
	if len(products) == 0 {
		text.WriteString("\n\nТоваров пока нет.")
	}
	c.send(ctx, bot, chatID, text.String(), inlineKeyboard(
		buttonRow("Создать товар", "product:create"),
		buttonRow("Назад", callbackRefresh),
	))
}

func (c *Controller) startProductCreation(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	current = current.ResetFlow()
	current.Step = session.StepProductTitle
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Введите название товара.", cancelKeyboard())
}

func (c *Controller) pickProductCategory(
	ctx context.Context,
	bot *telegramapi.Bot,
	chatID int64,
	userID int64,
	current session.Session,
	category string,
) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	if category != "games" && category != "money" {
		c.send(ctx, bot, chatID, "Неизвестная категория товара.", parentMenu())
		return
	}
	current.ProductDraft.Category = category
	current.Step = session.StepProductPrice
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Введите стоимость в баллах.", cancelKeyboard())
}

func (c *Controller) confirmProductCreation(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session) {
	draft := current.ProductDraft
	if draft.Title == "" || draft.Category == "" || draft.Price <= 0 {
		c.send(ctx, bot, chatID, "Данные товара устарели. Начните создание заново.", parentMenu())
		return
	}
	product, err := c.apiClient.CreateShopProduct(ctx, current.Token, familyquest.CreateShopProductRequest{
		Title: draft.Title, Description: draft.Description, Category: draft.Category, Price: draft.Price,
	})
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	current = current.ResetFlow()
	c.sessionStore.Set(userID, current)
	c.send(ctx, bot, chatID, "Товар «"+product.Title+"» создан.", parentMenu())
}

func (c *Controller) createPurchase(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session, productID string) {
	if current.Role != familyquest.RoleChild {
		c.send(ctx, bot, chatID, "Покупки доступны только ребёнку.", parentMenu())
		return
	}
	purchase, err := c.apiClient.CreatePurchase(ctx, current.Token, productID)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	c.send(ctx, bot, chatID, fmt.Sprintf("Покупка «%s» создана. %d баллов заморожено.", purchase.Product.Title, purchase.Product.Price), childMenu())
}

func (c *Controller) showPurchases(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session) {
	purchases, err := c.apiClient.ListPurchases(ctx, current.Token)
	if err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	names := make(map[string]string)
	if current.Role == familyquest.RoleParent {
		members, memberErr := c.apiClient.ListFamilyMembers(ctx, current.Token)
		if memberErr != nil {
			c.handleAPIError(ctx, bot, chatID, userID, memberErr)
			return
		}
		for _, member := range members {
			names[member.ID] = member.DisplayName
		}
	}
	rows := make([][]models.InlineKeyboardButton, 0)
	var text strings.Builder
	text.WriteString("Покупки")
	for _, purchase := range purchases {
		name := names[purchase.MemberID]
		if name != "" {
			fmt.Fprintf(&text, "\n\n%s: %s — %d баллов\nСтатус: %s", name, purchase.Product.Title, purchase.Product.Price, purchaseStatusLabel(purchase.Status))
		} else {
			fmt.Fprintf(&text, "\n\n%s — %d баллов\nСтатус: %s", purchase.Product.Title, purchase.Product.Price, purchaseStatusLabel(purchase.Status))
		}
		if current.Role == familyquest.RoleParent && purchase.Status == "pending" {
			rows = append(rows, buttonRow("Взять: "+purchase.Product.Title, "purchase:process:"+purchase.ID))
			rows = append(rows, buttonRow("Отменить: "+purchase.Product.Title, "purchase:cancel:"+purchase.ID))
		}
		if current.Role == familyquest.RoleParent && purchase.Status == "processing" {
			rows = append(rows, buttonRow("Выдано: "+purchase.Product.Title, "purchase:complete:"+purchase.ID))
			rows = append(rows, buttonRow("Отменить: "+purchase.Product.Title, "purchase:cancel:"+purchase.ID))
		}
		if current.Role == familyquest.RoleChild && purchase.Status == "pending" {
			rows = append(rows, buttonRow("Отменить: "+purchase.Product.Title, "purchase:cancel:"+purchase.ID))
		}
	}
	if len(purchases) == 0 {
		text.WriteString("\n\nПокупок пока нет.")
	}
	rows = append(rows, buttonRow("Назад", callbackRefresh))
	c.send(ctx, bot, chatID, text.String(), inlineKeyboard(rows...))
}

func (c *Controller) processPurchase(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session, id string) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	if _, err := c.apiClient.ProcessPurchase(ctx, current.Token, id); err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	c.send(ctx, bot, chatID, "Покупка взята в работу.", nil)
	c.showPurchases(ctx, bot, chatID, userID, current)
}

func (c *Controller) completePurchase(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session, id string) {
	if !c.requireParent(ctx, bot, chatID, current) {
		return
	}
	if _, err := c.apiClient.CompletePurchase(ctx, current.Token, id); err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	c.send(ctx, bot, chatID, "Покупка выдана, баллы списаны.", nil)
	c.showPurchases(ctx, bot, chatID, userID, current)
}

func (c *Controller) cancelPurchase(ctx context.Context, bot *telegramapi.Bot, chatID, userID int64, current session.Session, id string) {
	if _, err := c.apiClient.CancelPurchase(ctx, current.Token, id); err != nil {
		c.handleAPIError(ctx, bot, chatID, userID, err)
		return
	}
	c.send(ctx, bot, chatID, "Покупка отменена, баллы разморожены.", nil)
	c.showPurchases(ctx, bot, chatID, userID, current)
}

func purchaseStatusLabel(status string) string {
	switch status {
	case "pending":
		return "ожидает"
	case "processing":
		return "в работе"
	case "completed":
		return "выдана"
	case "cancelled":
		return "отменена"
	default:
		return status
	}
}
