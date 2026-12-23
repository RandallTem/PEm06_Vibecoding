package main

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	gigachat "github.com/tigusigalpa/gigachat-go"
	tele "gopkg.in/telebot.v3"
)

func loadEnv() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		if err := godotenv.Load(p); err == nil {
			return
		}
	}
}

func main() {
	loadEnv()

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("в .env задайте TELEGRAM_BOT_TOKEN")
	}

	authKey := os.Getenv("GIGACHAT_AUTH_KEY")
	if authKey == "" {
		log.Fatal("в .env задайте GIGACHAT_AUTH_KEY")
	}

	scope := os.Getenv("GIGACHAT_SCOPE")
	if scope == "" {
		scope = "GIGACHAT_API_PERS"
	}

	tokenManager := gigachat.NewTokenManager(
		authKey,
		gigachat.WithScope(scope),
		gigachat.WithInsecureSkipVerify(true),
	)

	giga := gigachat.NewClient(
		tokenManager,
		gigachat.WithDefaultModel(gigachat.GigaChat2), // GigaChat Lite
		gigachat.WithClientInsecureSkipVerify(true),
	)

	bot, err := tele.NewBot(tele.Settings{
		Token:  token,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		log.Fatal(err)
	}

	bot.Handle("/start", func(c tele.Context) error {
		return c.Send("Привет! Опиши ошибку или проблему в Go-коде — разберёт senior Go-разработчик через GigaChat.")
	})

	bot.Handle(tele.OnText, func(c tele.Context) error {
		userText := c.Text()
		userID := c.Sender().ID
		log.Printf("получено сообщение от пользователя %d: %q", userID, truncateForLog(userText, 50))

		_ = c.Notify(tele.Typing)

		messages := []gigachat.Message{
			{
				Role: "system",
				Content: "Ты — senior Go-разработчик с большим практическим опытом.\n\n" +
					"Задача:\n" +
					"- проанализируй описание ошибки или проблемы от пользователя;\n" +
					"- объясни вероятную причину;\n" +
					"- предложи конкретное решение;\n" +
					"- при необходимости покажи исправленный фрагмент кода.\n\n" +
					"Отвечай по делу, на русском языке.",
			},
			{Role: "user", Content: userText},
		}

		log.Printf("сообщение пользователя %d передано в GigaChat", userID)
		response, err := giga.Chat(
			messages,
			gigachat.WithModel(gigachat.GigaChat2), // GigaChat Lite → model id "GigaChat-2"
		)
		if err != nil {
			log.Printf("ошибка GigaChat для пользователя %d: %v", userID, err)
			return c.Send("Не удалось получить ответ от GigaChat. Попробуй ещё раз.")
		}

		answer := gigachat.ExtractContent(response)
		if answer == "" {
			log.Printf("GigaChat вернул пустой ответ пользователю %d", userID)
			return c.Send("GigaChat вернул пустой ответ.")
		}

		log.Printf("получен ответ от GigaChat для пользователя %d: %q", userID, truncateForLog(answer, 50))

		if err := c.Send(answer); err != nil {
			log.Printf("не удалось отправить ответ пользователю %d: %v", userID, err)
			return err
		}

		log.Printf("ответ отправлен пользователю %d", userID)
		return nil
	})

	log.Println("бот запущен")
	bot.Start()
}

func truncateForLog(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "..."
}
