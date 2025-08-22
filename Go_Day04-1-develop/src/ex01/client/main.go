package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/tidwall/gjson"
)

const (
	clientCertPath = "../../certificates/client/cert.pem"
	clientKeyPath  = "../../certificates/client/key.pem"
	caCertPath     = "../../certificates/minica.pem"
	serverURL      = "https://localhost:3333/buy_candy"
)

type BuyRequest struct {
	Money      int    `json:"money"`
	CandyType  string `json:"candyType"`
	CandyCount int    `json:"candyCount"`
}

// Создаём HTTP-клиент с поддержкой двустороннего TLS
func getHttpsClient() (*http.Client, error) {
    // Загружаем CA-сертификат
    caCert, err := os.ReadFile(caCertPath)
    if err != nil {
        return nil, fmt.Errorf("failed to read CA cert: %w", err)
    }

    // Добавляем в пул доверенных сертификатов
    caCertPool := x509.NewCertPool()
    if !caCertPool.AppendCertsFromPEM(caCert) {
        return nil, fmt.Errorf("failed to append CA cert")
    }

    // Загружаем клиентский сертификат и ключ
    clientCert, err := tls.LoadX509KeyPair(clientCertPath, clientKeyPath)
    if err != nil {
        return nil, fmt.Errorf("failed to load client cert: %w", err)
    }

    // Настройка TLS
    tlsConfig := &tls.Config{
        Certificates: []tls.Certificate{clientCert}, // Клиентский сертификат
        RootCAs:      caCertPool,                   // Доверенные CA
    }

    // Создаём HTTP-клиент с кастомным TLS-транспортом
    return &http.Client{
        Transport: &http.Transport{
            TLSClientConfig: tlsConfig,
        },
    }, nil
}

// Разбираем параметры командной строки
func parseParamsCL() (BuyRequest, error) {
	// Регистрация флагов
	candyType := flag.String("k", "", "Candy type 2-letter abbreviation")
	candyCount := flag.Int("c", 0, "Number of candies to buy")
	money := flag.Int("m", 0, "Amount of money given to the machine")

	// Сначала вызываем flag.Parse()
	flag.Parse()

	// Присваиваем значения флагов в структуру
	request := BuyRequest{
		CandyType:  *candyType,
		CandyCount: *candyCount,
		Money:      *money,
	}

	// Проверяем значения
	if request.CandyType == "" || request.CandyCount <= 0 || request.Money <= 0 {
		// Возвращаем ошибку, если флаги не заданы или заданы неправильно
		return BuyRequest{}, fmt.Errorf("invalid input: all flags (-k, -c, -m) are required")
	}
	return request, nil
}

func main() {
	// Парсим аргументы командной строки
	requestData, err := parseParamsCL()
	if err != nil {
		log.Fatal("Error parsing arguments:", err)
	}

	// Создаём HTTPS клиент
	client, err := getHttpsClient()
	if err != nil {
		log.Fatal("Failed to create HTTPS client:", err)
	}

	// Кодируем данные в JSON
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		log.Fatal("Failed to marshal JSON:", err)
	}

	// Отправляем POST-запрос
	resp, err := client.Post(serverURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatal("Failed to send request:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusCreated {
		// Читаем ответ от сервера
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatal("Failed to read response body:", err)
		}

		// Преобразуем body в строку перед использованием gjson
		responseString := string(body)

		// Получаем значение из JSON
		change := gjson.Get(responseString, "change")

		// Проверяем, найдено ли значение
		if !change.Exists() {
			log.Fatal("Field 'change' not found in JSON response")
		}

		// Печатаем результат
		fmt.Println("Thank you! Your change is " + change.String())
	} else {
		log.Fatal("Error:", resp.StatusCode)
	}
}