package main

import (
	polyglot "LanguageBase/LanguageBase"
	"fmt"
)

func main() {

	printSeparators()
	fmt.Println("LanguageBaseTestConsole")
	printSeparators()

	fmt.Println(polyglot.Pronouns)

	printSeparators()
	for k, v := range polyglot.Pronouns {
		fmt.Printf("%s:%s\n", k, v)
	}
	we := polyglot.Pronouns
	printSeparators()

	fmt.Println("\"Мы\" по-китайски:", we["we"].Translations[polyglot.Chinese])
}

func printSeparators() {
	const separators string = "==============================="
	fmt.Println(separators)
}
