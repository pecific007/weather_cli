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

	location, unit, err := get_user_input()
	if err != nil {
		fmt.Println("ERROR:", err)
	}

	apiURL := fmt.Sprintf("http://api.weatherapi.com/v1/current.json?key=%v&q=%v&aqi=no", key, location)

	weather, err := get_data_from_api(apiURL)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	print_data(weather, unit)
}

func print_data(w WeatherResponse, unit string) {
	fmt.Println("Time(iso): ", w.Location.Localtime)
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

func get_user_input() (string, string, error) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("City name: ")
	user_in_location, _, err := reader.ReadLine()
	errMsg := fmt.Sprintf("Could not read input: %v", err)
	if err != nil {
		return "", "", errors.New(errMsg)
	}
	location := strings.ToLower(string(user_in_location))

	fmt.Print("Unit[c/f]: ")
	user_in_unit, _, err := reader.ReadLine()
	if err != nil {
		return "", "", errors.New(errMsg)
	}
	unit := strings.ToLower(string(user_in_unit))

	return location, unit, nil
}
