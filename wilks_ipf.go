// Package wilksipf calculates powerlifting Wilks (classic), Wilks2 (2020),
// and IPF GL Points (2020) relative strength scores.
//
// Online calculators:
//   - Wilks Calculator: https://dotscalculator.com/wilks-calculator
//   - IPF GL Calculator: https://dotscalculator.com/ipf-gl-points-calculator
package wilksipf

import (
	"errors"
	"math"
	"strings"
)

const LbToKg = 0.45359237

type Sex string

const (
	Male   Sex = "male"
	Female Sex = "female"
)

type Equipment string

const (
	Raw      Equipment = "raw"
	Equipped Equipment = "equipped"
)

type Scores struct {
	Sex           Sex     `json:"sex"`
	BodyweightKg  float64 `json:"bodyweight_kg"`
	TotalKg       float64 `json:"total_kg"`
	Wilks         float64 `json:"wilks"`
	Wilks2        float64 `json:"wilks2"`
	IPFGLPoints   float64 `json:"ipf_gl_points"`
	IPFEquipment  Equipment `json:"ipf_equipment"`
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func normalizeSex(s string) (Sex, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "m", "male", "men":
		return Male, nil
	case "f", "female", "women":
		return Female, nil
	default:
		return "", errors.New("sex must be 'male' or 'female'")
	}
}

func poly(x, a, b, c, d, e, f float64) float64 {
	return a + b*x + c*x*x + d*math.Pow(x, 3) + e*math.Pow(x, 4) + f*math.Pow(x, 5)
}

// WilksCoefficient returns the classic 1995 Wilks coefficient for bodyweight in kg.
func WilksCoefficient(bwKg float64, sex Sex) float64 {
	if sex == Male {
		return 500.0 / poly(bwKg, -216.0475144, 16.2606339, -0.002388645, -0.00113732, 7.01863e-06, -1.291e-08)
	}
	return 500.0 / poly(bwKg, 594.31747775582, -27.23842536447, 0.82112226871, -0.00930733913, 4.731582e-05, -9.054e-08)
}

// Wilks2Coefficient returns the updated 2020 Wilks2 coefficient for bodyweight in kg.
func Wilks2Coefficient(bwKg float64, sex Sex) float64 {
	if sex == Male {
		return 600.0 / poly(bwKg, 47.46178854, 8.472061379, 0.07369410346, -0.001395833811, 7.07665973070743e-06, -1.20804336482315e-08)
	}
	return 600.0 / poly(bwKg, -125.4255398, 13.71219419, -0.03307250631, -0.001050400051, 9.38773881462799e-06, -2.3334613884954e-08)
}

// IPFGLCoefficient returns the 2020 IPF GL 3-lift coefficient for bodyweight in kg.
func IPFGLCoefficient(bwKg float64, sex Sex, eq Equipment) float64 {
	var a, b, c float64
	if sex == Male {
		if eq == Equipped {
			a, b, c = 1236.25115, 1449.21864, 0.01644
		} else {
			a, b, c = 1199.72839, 1025.18162, 0.00921
		}
	} else {
		if eq == Equipped {
			a, b, c = 758.63878, 949.31382, 0.02435
		} else {
			a, b, c = 610.32796, 1045.59282, 0.03048
		}
	}
	denom := a - b*math.Exp(-c*bwKg)
	if denom <= 0 {
		return 0
	}
	return 100.0 / denom
}

// Calculate computes classic Wilks, Wilks2, and IPF GL Points for a lifter.
func Calculate(bodyweight, total float64, sexStr string, unit string, eq Equipment) (Scores, error) {
	sex, err := normalizeSex(sexStr)
	if err != nil {
		return Scores{}, err
	}
	if bodyweight <= 0 || total <= 0 {
		return Scores{}, errors.New("bodyweight and total must be positive")
	}
	bwKg, totKg := bodyweight, total
	if strings.ToLower(strings.TrimSpace(unit)) == "lb" {
		bwKg = bodyweight * LbToKg
		totKg = total * LbToKg
	}
	if eq == "" {
		eq = Raw
	}
	return Scores{
		Sex:          sex,
		BodyweightKg: round2(bwKg),
		TotalKg:      round2(totKg),
		Wilks:        round2(totKg * WilksCoefficient(bwKg, sex)),
		Wilks2:       round2(totKg * Wilks2Coefficient(bwKg, sex)),
		IPFGLPoints:  round2(totKg * IPFGLCoefficient(bwKg, sex, eq)),
		IPFEquipment: eq,
	}, nil
}
