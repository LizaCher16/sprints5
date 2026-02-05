package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
	// TODO: добавить поля
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	slice := strings.Split(datastring, ",")
	if len(slice) != 3 {
		return errors.New("Некорректный ввод данных")
	}
	num, err := strconv.Atoi(slice[0])
	if err != nil {
		return errors.New("Не получилось конвертировать количество шагов")
	}
	if num <= 0 {
		return errors.New("количество шагов должно быть положительным")
	}
	t.Steps = num
	t.TrainingType = slice[1]
	duration, err := time.ParseDuration(slice[2])
	if err != nil {
		return errors.New("Не получилось конвертировать время тренировки")
	}
	if duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var spentCalories float64
	var err error
	switch t.TrainingType {
	case "Ходьба", "Хотьба", "хотьба", "ходьба":
		spentCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, time.Duration(t.Duration))
		if err != nil {
			return "", errors.New("Не получилось рассчитать калории Хотьба")
		}
	case "бег", "Бег":
		spentCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", errors.New("Не получилось рассчитать каллории Бег")
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, spentCalories)
	return result, nil
}
