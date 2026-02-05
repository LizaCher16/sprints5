package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
	// TODO: добавить поля
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	slice := strings.Split(datastring, ",")
	if len(slice) != 2 {
		return errors.New("Не получилось конвертировать строку")
	}
	num, err := strconv.Atoi(slice[0])
	if err != nil {
		return errors.New("не получилось конвертировать количество шагов")
	}
	if num <= 0 {
		return errors.New("количество шагов должно быть положительным")
	}
	ds.Steps = num
	duration, err := time.ParseDuration(slice[1])
	if err != nil {
		return errors.New("Не получилось конвертировать время")
	}
	if duration <= 0 {
		return errors.New("продолжительность должна быть положительной")
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", errors.New("не получилось рассчитать калории")
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, spentCalories)
	return result, nil
}
