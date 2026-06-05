package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		fmt.Println("Error loading .env file:", err)
		return
	}
	key := os.Getenv("APIKEY")

	location, err := get_user_input("City name")
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	apiURL := fmt.Sprintf("http://api.weatherapi.com/v1/current.json?key=%v&q=%v&aqi=no", key, location)

	weather, err := get_data_from_api(apiURL)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	if weather.Error.Code != 0 {
		fmt.Println("ERROR: Invalid location.")
		fmt.Println("Error Code:", weather.Error.Code)
		fmt.Println("\033[31mError Mesg:", weather.Error.Message, "\033[0m")
		return
	}

	unit, err := get_user_input("Unit[c/f]")
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	print_data(weather, unit)
}

func print_data(w WeatherResponse, unit string) {
	fmt.Println("Time(iso): ", w.Location.Localtime)
	fmt.Println("City     : ", w.Location.Name)
	fmt.Println("Country  : ", w.Location.Country)
	if unit == "c" || unit == "celcius" {
		fmt.Println("Temp C   : ", w.Current.TempC)
	} else {
		fmt.Println("Temp F   : ", w.Current.TempF)
	}
	fmt.Println("Condition: ", w.Current.Condition.Text)
	fmt.Println("Humidity : ", w.Current.Humidity)
	fmt.Println("Uv       : ", w.Current.Uv)
}

func get_data_from_api(apiURL string) (WeatherResponse, error) {
	response, err := http.Get(apiURL)
	errMsg := fmt.Sprintf("Error connecting to API: %v", err)
	if err != nil {
		return WeatherResponse{}, errors.New(errMsg)
	}
	defer response.Body.Close()
	var weather WeatherResponse
	err = json.NewDecoder(response.Body).Decode(&weather)
	if err != nil {
		errMsg = fmt.Sprintf("Error decoding json: %v", err)
		return WeatherResponse{}, errors.New(errMsg)
	}
	return weather, nil
}

func get_user_input(prompt string) (string, error) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("%v: ", prompt)
	user_input, _, err := reader.ReadLine()
	if err != nil {
		errMsg := fmt.Sprintf("Error getting input: %v", err)
		return "", errors.New(errMsg)
	}
	inputLowCase := strings.ToLower(string(user_input))
	var result []rune
	for _, c := range inputLowCase {
		switch c {
		case ' ':
			c = '+'

		case '"':
			c = '\''
		}

		result = append(result, c)
	}
	return string(result), nil
}
