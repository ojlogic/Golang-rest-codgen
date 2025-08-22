package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"server/api"

	"github.com/labstack/echo/v4"
)

const (
	// Путь к сертификату и ключу сервера
	serverCertPath = "../../certificates/localhost/cert.pem"
	serverKeyPath  = "../../certificates/localhost/key.pem"
	// Путь к сертификату CA для проверки клиентских сертификатов
	caCertPath     = "../../certificates/minica.pem"
)

// Функция для загрузки и проверки CA-сертификата
func loadCACert(caCertPath string) (*x509.CertPool, error) {
	// Чтение CA-сертификата из файла
	caCert, err := os.ReadFile(caCertPath)
	if err != nil {
		// Если не удалось прочитать файл, выводим ошибку
		return nil, fmt.Errorf("failed to read CA cert: %v", err)
	}

	// Создаем новый пул сертификатов
	caCertPool := x509.NewCertPool()
	// Добавляем CA-сертификат в пул. Если не удалось, возвращаем ошибку
	if !caCertPool.AppendCertsFromPEM(caCert) {
		return nil, errors.New("failed to append CA cert")
	}
	// Возвращаем пул доверенных сертификатов
	return caCertPool, nil
}

func main() {
	// Загружаем CA для валидации клиентских сертификатов
	caCertPool, err := loadCACert(caCertPath)
	if err != nil {
		// Если не удалось загрузить CA-сертификат, завершаем выполнение
		//  программы
		log.Fatal(err)
	}

	// Загружаем серверный сертификат и ключ для шифрования
	cert, err := tls.LoadX509KeyPair(serverCertPath, serverKeyPath)
	if err != nil {
		// Если не удалось загрузить сертификат сервера, завершаем выполнение
		//  программы
		log.Fatalf("Failed to load server certificate: %v", err)
	}

	// Настройка TLS
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert}, // Устанавливаем сертификат 
		// сервера
		ClientAuth:   tls.RequireAndVerifyClientCert, // Требуем сертификат 
		// клиента 
		// для подключения
		ClientCAs:    caCertPool, // Устанавливаем пул доверенных CA для 
		// проверки сертификатов клиента
	}

	// Создаём экземпляр Echo-сервера
	e := echo.New()

	// Создаём сервер API с помощью уже зарегистрированных обработчиков
	server := &api.Server{}
	api.RegisterHandlers(e, server)

	// Настроим HTTP-сервер с поддержкой TLS
	s := &http.Server{
		Addr:      ":3333",   // Указываем порт для сервера
		Handler:   e,         // Устанавливаем Echo как обработчик запросов
		TLSConfig: tlsConfig, // Указываем TLS-конфигурацию
	}

	// Логируем сообщение, что сервер запущен
	log.Println("Server is listening on port :3333")

	// Запускаем сервер с поддержкой TLS, используя серверный сертификат и ключ
	log.Fatal(s.ListenAndServeTLS(serverCertPath, serverKeyPath))
}