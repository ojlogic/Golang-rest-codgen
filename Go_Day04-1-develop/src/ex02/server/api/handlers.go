package api

import (
	"fmt"
	"net/http"
	"encoding/json"

	"github.com/labstack/echo/v4"
)

// Определение структуры CandyOrder, которая представляет заказ на покупку конфет.
// Включает три поля:
// - Money (int) — сумма денег, которую покупатель предоставляет.
// - CandyType (string) — тип конфет, которые хочет купить пользователь.
// - CandyCount (int) — количество конфет, которое он хочет приобрести.
type CandyOrder struct {
	Money      int    `json:"money"`      // JSON-ключ: "money"
	CandyType  string `json:"candyType"`  // JSON-ключ: "candyType"
	CandyCount int    `json:"candyCount"` // JSON-ключ: "candyCount"
}

// Структура ResponseSuccess используется для ответа в случае успешной покупки
//
//	конфет.
//
// Содержит два поля:
// - Change (int) — сдача, которую получит покупатель.
// - Thanks (string) — благодарственное сообщение.
type ResponseSuccess struct {
	Change int    `json:"change"` // JSON-ключ: "change"
	Thanks string `json:"thanks"` // JSON-ключ: "thanks"
}

// Структура ResponseError представляет сообщение об ошибке в случае
//
//	некорректного запроса.
//
// Содержит одно поле:
// - Error (string) — строка с описанием ошибки.
type ResponseError struct {
	Error string `json:"error"` // JSON-ключ: "error"
}

// Определение структуры Server, которая будет обрабатывать HTTP-запросы.
type Server struct{}

// Определяем карту (словарь) candyPrices, в которой хранятся цены конфет в
// центах.
// Ключи — сокращённые названия конфет, значения — их стоимость.
var candyPrices = map[string]int{
	"CE": 10, // Cool Eskimo — 10 центов
	"AA": 15, // Apricot Aardvark — 15 центов
	"NT": 17, // Natural Tiger — 17 центов
	"DE": 21, // Dazzling Elderberry — 21 цент
	"YR": 23, // Yellow Rambutan — 23 цента
}

// Метод BuyCandy обрабатывает HTTP-запрос на покупку конфет.
// Он получает JSON-данные от клиента, проверяет их корректность,
// вычисляет стоимость заказа и возвращает соответствующий ответ.
func (s *Server) BuyCandy(ctx echo.Context) error {
	var order CandyOrder // Создаём переменную order типа CandyOrder для
	// хранения входных данных.

	// Используем ctx.Bind(&order) для десериализации (разбора) JSON-запроса
	// в структуру order.
	if err := ctx.Bind(&order); err != nil {
		// Если не удалось разобрать JSON (например, формат некорректный),
		// возвращаем ошибку 400 Bad Request с соответствующим сообщением
		// в формате json.
		return ctx.JSON(http.StatusBadRequest,
			ResponseError{"Invalid input format"})
	}

	// Проверяем, что пользователь запросил хотя бы одну конфету.
	if order.CandyCount <= 0 {
		return ctx.JSON(http.StatusBadRequest,
			ResponseError{"Candy count must be positive"})
	}

	// Получаем цену за одну конфету по переданному типу конфет (CandyType).
	price, ok := candyPrices[order.CandyType]
	if !ok {
		// Если введённый тип конфет отсутствует в списке (неизвестный тип),
		// возвращаем ошибку 400 Bad Request.
		return ctx.JSON(http.StatusBadRequest,
			ResponseError{"Invalid candy type"})
	}

	// Вычисляем общую стоимость заказа.
	totalCost := price * order.CandyCount

	// Проверяем, хватает ли у пользователя денег для покупки.
	if order.Money < totalCost {
		// Если денег не хватает, возвращаем ошибку 402 Payment Required
		// и сообщаем пользователю, сколько ему не хватает.
		return ctx.JSON(http.StatusPaymentRequired, ResponseError{
			Error: "You need " +
				fmt.Sprintf("%d", totalCost-order.Money) +
				" more money!",
		})
	}

	// Если все проверки пройдены, оформляем успешный ответ:
	// - Отправляем благодарственное сообщение.
	// - Вычисляем сдачу (разницу между переданными деньгами и стоимостью заказа).
	response := ResponseSuccess{
		Thanks: CowSay("Thank you!"),
		Change: order.Money - totalCost,
	}


	// это чтобы скобочки отобрадались как скобочки <> а не как \u003c
	ctx.Response().Header().Set("Content-Type", "application/json; charset=utf-8")
	ctx.Response().WriteHeader(http.StatusCreated)
	encoder := json.NewEncoder(ctx.Response())
	encoder.SetEscapeHTML(false)
	return encoder.Encode(response)
}
