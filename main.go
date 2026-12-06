package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"smsservice/adapters"
	"smsservice/application"
	"smsservice/domain"
)

func main() {
	if err := run(); err != nil {
		log.Fatal("ошибка запуска или остановки сервиса: ", err)
	}
}

func run() (err error) {
	c, err := loadConfig()
	if err != nil {
		return err
	}
	logger, err := adapters.NewFileLogger(c.LogPath)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := logger.Close(); err == nil {
			err = closeErr
		}
	}()
	metrics := &adapters.Counters{}
	service := &application.Service{Parser: domain.NewParser(), Logger: logger, Metrics: metrics, MaxTextLength: c.MaxTextLength}
	if c.ExtensionsEnabled {
		bank, err := adapters.LoadBank(c.CardsPath)
		if err != nil {
			return err
		}
		service.Clarifier = adapters.NewClarifier(bank, c.MaxDialogs, c.DialogDuration)
	}
	server := &http.Server{
		Addr:         c.Address,
		Handler:      adapters.NewHandler(service, metrics, c.MaxRequestBytes),
		ReadTimeout:  c.ReadDuration,
		WriteTimeout: c.WriteDuration,
		IdleTimeout:  c.IdleDuration,
	}
	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

type Config struct {
	Address           string        `json:"address"`
	LogPath           string        `json:"log_path"`
	CardsPath         string        `json:"cards_path"`
	ExtensionsEnabled bool          `json:"extensions_enabled"`
	MaxTextLength     int           `json:"max_text_length"`
	MaxRequestBytes   int64         `json:"max_request_bytes"`
	MaxDialogs        int           `json:"max_dialogs"`
	DialogTTL         string        `json:"dialog_ttl"`
	ReadTimeout       string        `json:"read_timeout"`
	WriteTimeout      string        `json:"write_timeout"`
	IdleTimeout       string        `json:"idle_timeout"`
	ReadDuration      time.Duration `json:"-"`
	WriteDuration     time.Duration `json:"-"`
	IdleDuration      time.Duration `json:"-"`
	DialogDuration    time.Duration `json:"-"`
}

func loadConfig() (Config, error) {
	var c Config
	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		path = "config.json"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, err
	}
	if v := os.Getenv("APP_ADDR"); v != "" {
		c.Address = v
	}
	if v := os.Getenv("LOG_PATH"); v != "" {
		c.LogPath = v
	}
	if v := os.Getenv("EXTENSIONS_ENABLED"); v != "" {
		c.ExtensionsEnabled, err = strconv.ParseBool(v)
		if err != nil {
			return c, err
		}
	}
	if c.Address == "" || c.LogPath == "" || c.MaxTextLength <= 0 || c.MaxRequestBytes <= 0 || c.MaxDialogs <= 0 {
		return c, errors.New("invalid configuration")
	}
	for _, item := range []struct {
		text   string
		target *time.Duration
	}{
		{c.DialogTTL, &c.DialogDuration}, {c.ReadTimeout, &c.ReadDuration},
		{c.WriteTimeout, &c.WriteDuration}, {c.IdleTimeout, &c.IdleDuration},
	} {
		duration, err := time.ParseDuration(item.text)
		if err != nil || duration <= 0 {
			return c, errors.New("invalid timeout")
		}
		*item.target = duration
	}
	return c, nil
}
