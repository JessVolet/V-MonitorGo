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

func ConvertToMB (content float64) (float64) {
	result := content / 1024
	result = math.Round(result*100) / 100
	return result
}

func ConvertToGB (content float64) (float64) {
	result := content / 1024
	result = result / 1024
	result = math.Round(result*100) / 100
	return result
}