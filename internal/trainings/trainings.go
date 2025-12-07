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
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	sliceDatastring := strings.Split(datastring, ",")
	if len(sliceDatastring) != 3 {
		return errors.New("invalid format")
	}
	t.Steps, err = strconv.Atoi(sliceDatastring[0])
	if err != nil {
		return err
	}
	if t.Steps <= 0 {
		return errors.New("steps must be greater than 0")
	}
	t.TrainingType = strings.TrimSpace(sliceDatastring[1])
	t.Duration, err = time.ParseDuration(sliceDatastring[2])
	if err != nil {
		return err
	}
	if t.Duration <= 0 {
		return errors.New("duration must be greater than 0")
	}
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	default:
		return "", errors.New("unknown training type")
	}

	if err != nil {
		return "", err
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, calories)
	return result, nil
}
