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
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	sliceDatastring := strings.Split(datastring, ",")
	if len(sliceDatastring) != 2 {
		return errors.New("invalid format")
	}
	ds.Steps, err = strconv.Atoi(sliceDatastring[0])
	if err != nil {
		return err
	}
	if ds.Steps <= 0 {
		return errors.New("steps must be greater than 0")
	}
	ds.Duration, err = time.ParseDuration(sliceDatastring[1])
	if err != nil {
		return err
	}
	if ds.Duration <= 0 {
		return errors.New("duration must be greater than 0")
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return result, nil
}
