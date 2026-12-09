package core

import(
	"os"
	"fmt"
	"strings"
	"strconv"
)

func Uptime() ([2]int, error) {
	
	crudo, err := os.ReadFile("/proc/uptime")

	if err != nil {
		return [2]int{}, fmt.Errorf("Can't read the uptime system: %w", err)
	}

	text := strings.Fields(string(crudo))
	data, err := strconv.ParseFloat(text[0], 64)

	if err != nil {
		return [2]int{}, fmt.Errorf("Imposible to read: %w", err)
	}
	return uptimeString(data)
}

func uptimeString(dataR float64) ([2]int, error) {
	data := int(dataR) 
	dataH := data / 3600
	dataM := (data % 3600) /60

	list := [2]int{dataH, dataM}
	return list, nil
}