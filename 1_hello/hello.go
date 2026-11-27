package main

import "fmt"

const (
	defaultGreetingEnding = "World"
	englishGreeting       = "Hello"

	spanish = "esp"
	french  = "fr"
	russian = "ru"

	spanishGreeting = "Hola"
	frenchGreeting  = "Bonjour"
	russianGreeting = "Privet"
)

func GetGreeting(name, lang string) string {
	if name == "" {
		name = defaultGreetingEnding
	}

	return fmt.Sprintf("%s, %s!", getLangGreeting(lang), name)
}

func getLangGreeting(lang string) (greeting string) {
	switch lang {
	case spanish:
		greeting = spanishGreeting
	case french:
		greeting = frenchGreeting
	case russian:
		greeting = russianGreeting
	default:
		greeting = englishGreeting
	}
	return
}

func main() {
	fmt.Println(GetGreeting("Peter", ""))
}
