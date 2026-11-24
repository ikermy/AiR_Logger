package logger

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// GetUserLogs утилита для выборки логов
func GetUserLogs(logFilePath string, userID uint64, writer func(string)) error {
	logMsg := func(msg string) {
		if writer != nil {
			writer(msg)
		} else {
			fmt.Println(msg)
		}
	}

	file, err := os.Open(logFilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	userPattern := fmt.Sprintf("[USER:%d]", userID)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, userPattern) {
			logMsg(line)
		}
	}
	return scanner.Err()
}

// countFormatVerbs считает количество глаголов форматирования в строке
// (каждый '%', кроме парного "%%").
func countFormatVerbs(format string) int {
	n := 0
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		if i+1 < len(format) && format[i+1] == '%' {
			i++
			continue
		}
		n++
	}
	return n
}

// extractUserID отделяет необязательный userID от аргументов логирования.
//
// Соглашение: userID передаётся ДОПОЛНИТЕЛЬНЫМ последним аргументом сверх
// формата. Поэтому если аргументов не больше, чем глаголов в format, все они
// нужны для fmt.Sprintf и userID не извлекаем — иначе значения вроде uint64
// (model_id, respId) ошибочно трактовались бы как userID и исчезали из строки
// ("%!d(MISSING)"). Пустой format (Infoln/Fatal) — userID это последний arg.
func extractUserID(format string, args []interface{}) (uint64, bool, []interface{}) {
	if len(args) == 0 {
		return 0, false, args
	}
	if format != "" && len(args) <= countFormatVerbs(format) {
		return 0, false, args
	}
	switch uid := args[len(args)-1].(type) {
	case uint64:
		return uid, true, args[:len(args)-1]
	case uint32:
		// Обратная совместимость с сервисами, ещё не перешедшими на uint64.
		return uint64(uid), true, args[:len(args)-1]
	}
	return 0, false, args
}
