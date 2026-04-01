package logs

import (
	"LogBot/config"
	"LogBot/telegram"
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type LogEntry struct {
	Level string
	Line  string
}

type LogProcessor struct {
	bot         *tgbotapi.BotAPI
	config      *config.Config
	patterns    []*regexp.Regexp
	textLines   map[string]struct{}
	subscribers *telegram.Subscribers
	mux         sync.Mutex
	pendingLogs []LogEntry
	blockedTime time.Time
}

func NewProcessor(cfg *config.Config, bot *tgbotapi.BotAPI, subscribers *telegram.Subscribers) (*LogProcessor, error) {
	if len(cfg.ErrorPatterns) == 0 {
		return nil, fmt.Errorf("no patterns provided in config")
	}

	compiledLines := make([]*regexp.Regexp, 0, len(cfg.ErrorPatterns))
	for _, pattern := range cfg.ErrorPatterns {
		reg, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid pattern: %w", err)
		}
		compiledLines = append(compiledLines, reg)
	}

	return &LogProcessor{
		bot:         bot,
		config:      cfg,
		patterns:    compiledLines,
		textLines:   make(map[string]struct{}),
		subscribers: subscribers,
		pendingLogs: make([]LogEntry, 0),
	}, nil
}

func (processor *LogProcessor) Start(logFile string) {
	logTicker := time.NewTicker(time.Duration(processor.config.PollIntervalSec) * time.Second)
	sendTicker := time.NewTicker(5 * time.Second)
	defer logTicker.Stop()
	defer sendTicker.Stop()

	log.Printf("Мониторинг файла %s запущен", logFile)

	for {
		select {
		case <-logTicker.C:
			processor.processFile(logFile)
		case <-sendTicker.C:
			processor.flushLogs()
		}
	}
}

func (processor *LogProcessor) processFile(logFile string) {
	file, err := os.Open(logFile)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("Файл %s не найден", logFile)
			return
		}
		log.Printf("Ошибка открытия лог-файла: %v", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	buff := make([]byte, 0, 1024)
	scanner.Buffer(buff, 1024*1024)

	levelRegexp := regexp.MustCompile(`\[(DEBUG|INFO|ERROR)\]`)

	for scanner.Scan() {
		line := scanner.Text()

		if !processor.matchPattern(line) {
			continue
		}

		hash := hashLine(line)
		if _, exists := processor.textLines[hash]; exists {
			continue
		}

		levelMatch := levelRegexp.FindStringSubmatch(line)
		if len(levelMatch) != 2 {
			continue
		}

		processor.textLines[hash] = struct{}{}
		processor.enquueLog(LogEntry{
			Level: levelMatch[1],
			Line:  line,
		})
		log.Printf("Найден лог: %s", line)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Ошибка чтения лог-файла: %v", err)
	}
}

func (processor *LogProcessor) enquueLog(entry LogEntry) {
	processor.mux.Lock()
	defer processor.mux.Unlock()

	processor.pendingLogs = append(processor.pendingLogs, entry)
}

func (processor *LogProcessor) flushLogs() {
	processor.mux.Lock()
	defer processor.mux.Unlock()

	if len(processor.pendingLogs) == 0 {
		return
	}

	if time.Now().Before(processor.blockedTime) {
		return
	}

	for _, id := range processor.subscribers.List() {
		userLevel := processor.subscribers.GetLevel(id)

		filtered := make([]string, 0)
		for _, entry := range processor.pendingLogs {
			if entry.Level == userLevel {
				filtered = append(filtered, entry.Line)
			}
		}

		if len(filtered) == 0 {
			continue
		}

		message := "Найденные логи:\n" + strings.Join(filtered, "\n")

		if len(message) > 3500 {
			message = message[:3500]
		}

		err := telegram.SendMessage(processor.bot, id, message)
		if err != nil {
			log.Printf("Ошибка отправки сообщения в чат %d: %v", id, err)

			retryAfter := telegram.ParseRetryAfter(err)
			if retryAfter > 0 {
				processor.blockedTime = time.Now().Add(time.Duration(retryAfter) * time.Second)
				log.Printf("Ограничение на отправку сообщений превышено. Пауза %d сек.", retryAfter)
				return
			}
		}
	}

	processor.pendingLogs = processor.pendingLogs[:0]
}

func (processor *LogProcessor) matchPattern(line string) bool {
	for _, pattern := range processor.patterns {
		if pattern.MatchString(line) {
			return true
		}
	}
	return false
}

func hashLine(line string) string {
	sum := sha256.Sum256([]byte(line))
	return hex.EncodeToString(sum[:])
}
