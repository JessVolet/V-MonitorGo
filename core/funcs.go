package core

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func SearchOnList(content string, search string) (float64, error) {

	lines := strings.Split(content, "\n")

	for _, line := range lines {
		if strings.HasPrefix(line, search) {
			result := strings.Fields(line)
			// Verify
			if len(result) < 2 {
				return 0, fmt.Errorf("Error on format %s", search)	
			}
			return strconv.ParseFloat(result[1], 64)
		}
	}
	return 0, fmt.Errorf("The content dont have: %s", search)
}

func SearchStringOnList(content string, key string) (string, error) {

	lines := strings.Split(content, "\n")

	for _, line := range lines {
		if strings.HasPrefix(line, key + "=") {
			value := strings.TrimPrefix(line, key+"=")
			value = strings.Trim(value, "\"")
			return value, nil
		}
	}
	return "", fmt.Errorf("The content dont have: %s", key)
}

func Round2(val float64) float64 {
	return math.Round(val*100) / 100
}

func ConvertToMB(content float64) float64 {
	return Round2(content / 1024)
}

func ConvertToGB(content float64) float64 {
	return Round2(content / 1024 / 1024)
}

func BytesToMB(bytes uint64) float64 {
	return Round2(float64(bytes) / (1024 * 1024))
}

func BytesToGB(bytes uint64) float64 {
	return Round2(float64(bytes) / (1024 * 1024 * 1024))
}