package main

func Hello(name, lang string) string {

	greetings := map[string]string{
		"pt-BR": "Olá, ",
		"en":    "Hello, ",
	}

	hello := getGreeting(lang, greetings)

	if name == "" {
		name = "World"
	}

	return hello + name + "!"
}

func getGreeting(lang string, languages map[string]string) string {
	hello, ok := languages[lang]

	if !ok {
		return languages["en"]
	}

	return hello
}
