package main

import "fmt"

type Lang int

const (
	english Lang = iota
	french
	spanish
	russian
)

var langMap = map[Lang]string{
	english: "en",
	spanish: "esp",
	french:  "fr",
	russian: "ru",
}

var greetingsByLang = map[Lang]string{
	english: "Hello",
	spanish: "Hola",
	french:  "Bonjour",
	russian: "Privet",
}

func (l Lang) String() string {
	return langMap[l]
}

func (l Lang) Greeting() string {
	return greetingsByLang[l]
}

const defaultGreetingEnding = "World"

func GetGreeting(name string, lang Lang) string {
	if name == "" {
		name = defaultGreetingEnding
	}

	return fmt.Sprintf("%s, %s!", lang.Greeting(), name)
}

func main() {
	fmt.Println(GetGreeting("Peter", english))
}
