# Weather CLI

Weather CLI is a command line program that makes `http` request to https://www.weatherapi.com to retrieve data.
It takes the name of city and temperature unit from `stdin`

### Example:
``` bash
$ go build && ./weather_cli # to compile and run the program
  City name: LA
  Unit[c/f]: c
  Time(iso):  2026-06-04 09:48
  Country  :  United States of America
  Temp C   :  17.8
  Condition:  Mist
  Humidity :  81
  Uv       :  3.4
```
