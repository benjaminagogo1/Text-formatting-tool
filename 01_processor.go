package main

func ProcessText(text string) string {
	text = ApplyConversions(text)
	text = ApplyCase(text)
	text = FixPunctuation(text)
	text = FixQuotes(text)
	text = FixArticles(text)
	return text
}