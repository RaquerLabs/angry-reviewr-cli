// Package review implements the Angry Reviewer style checks.
// The rules are ported from python/source/processing.py and rules.py.
package review

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Review runs every rule on the text lines and returns the advice messages.
func Review(lines []string, english string) []string {
	var results []string

	if isLatexText(lines) {
		results = append(results, titleLength(lines)...)
		results = append(results, abstractLength(lines)...)
		results = append(results, references(lines)...)
		results = append(results, latexBestPractices(lines)...)
	}

	results = append(results, introPatterns(lines)...)
	results = append(results, elementAdvice(lines)...)
	results = append(results, abbreviationAdvice(lines)...)
	results = append(results, difficultWords(lines)...)

	for index, line := range lines {
		if !isValidLine(line) {
			continue
		}
		results = append(results, checkBadPatterns(line, index)...)
		results = append(results, checkVeryPhrases(line, index)...)
		results = append(results, checkInConclusions(line, index, lines)...)
		results = append(results, checkCommaAfter(line, index)...)
		results = append(results, checkFigureReferences(line, index)...)
		results = append(results, checkNumbersNextToUnits(line, index)...)
		results = append(results, checkBritishSpelling(line, index, english)...)
		results = append(results, checkOvercitation(line, index)...)
		results = append(results, checkRedundancy(line, index)...)
		results = append(results, checkNegatives(line, index)...)
		results = append(results, checkAbsolutes(line, index)...)
		results = append(results, checkSentenceLength(line, index)...)
		results = append(results, checkComparingAbsolutes(line, index)...)
		results = append(results, checkCliches(line, index)...)
		results = append(results, checkNumbersWithS(line, index)...)
		results = append(results, checkLawNames(line, index)...)
		results = append(results, checkExtremeQuantities(line, index)...)
		results = append(results, checkNumberOfTimes(line, index)...)
	}

	if len(results) == 0 {
		return []string{"Looks like this text is perfect!"}
	}
	return results
}

func isValidLine(line string) bool {
	return utf8.RuneCountInString(line) > 1 && line[0] != '%'
}

func uniteValidLines(lines []string) string {
	var builder strings.Builder
	for _, line := range lines {
		if isValidLine(line) {
			builder.WriteString(line)
		}
	}
	return builder.String()
}

func contains(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

func checkBadPatterns(line string, index int) []string {
	var mistakes []string
	for _, entry := range badPatterns {
		if strings.Contains(line, entry.Pattern) {
			mistakes = append(mistakes, fmt.Sprintf("Line %d. %s", index+1, entry.Advice))
		}
	}
	return mistakes
}

func checkCommaAfter(line string, index int) []string {
	var mistakes []string
	for _, phrase := range commaAfter {
		if strings.Contains(line, phrase) {
			word := strings.TrimSuffix(phrase, " ")
			mistakes = append(mistakes, fmt.Sprintf("Line %d. Might need a comma after \"%s\".", index+1, word))
		}
	}
	return mistakes
}

func checkVeryPhrases(line string, index int) []string {
	var mistakes []string
	for _, entry := range veryPhrases {
		if strings.Contains(line, entry.Pattern) {
			mistakes = append(mistakes, fmt.Sprintf("Line %d. Consider replacing \"%s\" with words like \"%s\" etc", index+1, entry.Pattern, entry.Advice))
		}
	}
	return mistakes
}

func checkFigureReferences(line string, index int) []string {
	if utf8.RuneCountInString(line) <= 5 {
		return nil
	}
	runes := []rune(line)
	var mistakes []string
	start := string(runes[:4])
	if strings.Contains(start, "Fig.") || strings.Contains(start, "Figs.") {
		mistakes = append(mistakes, fmt.Sprintf("Line %d. The word \"Fig.\" in the beginning of a sentence can usually be spelled out, e.g. \"Figure 1 shows\"", index+1))
	}
	if strings.Contains(string(runes[7:]), "Figure ") {
		mistakes = append(mistakes, fmt.Sprintf("Line %d. Most journals prefer shortening the word \"Figure\" as \"Fig.\" if it is not opening the sentence.", index+1))
	}
	return mistakes
}

func checkNumbersNextToUnits(line string, index int) []string {
	var mistakes []string
	for number := 0; number < 9; number++ {
		for _, unit := range units {
			tight := fmt.Sprintf("%d%s", number, unit)
			if strings.Contains(line, tight+" ") ||
				strings.Contains(line, tight+".") ||
				strings.Contains(line, tight+",") {
				mistakes = append(mistakes, fmt.Sprintf("Line %d. Put a space between the digit %d and the unit %s", index+1, number, unit))
			}
		}
		percentWithSpace := fmt.Sprintf("%d %%", number)
		escapedPercentWithSpace := fmt.Sprintf("%d \\%%", number)
		if strings.Contains(line, percentWithSpace) || strings.Contains(line, escapedPercentWithSpace) {
			mistakes = append(mistakes, fmt.Sprintf("Line %d. Percent sign \"%%\" should follow numberals without a space, i.e. %d%%", index+1, number))
		}
	}
	return mistakes
}

func elementAdvice(lines []string) []string {
	entireText := uniteValidLines(lines)
	var found []string
	for _, element := range elements {
		occurrence := strings.Count(entireText, " "+element+" ")
		if occurrence > 0 && occurrence < 5 {
			found = append(found, element)
		}
	}
	return symbolGroupAdvice(found,
		"The symbol %s occurs only a few times. Since most readers do not know how to read all chemical symbols, just write actual name of the element each time. For example \"silicon wafer\".",
		"The symbols %s occur only a few times each. Since most readers do not know how to read all chemical symbols, just write actual names of the elements each time. For example \"silicon wafer\".")
}

func abbreviationAdvice(lines []string) []string {
	entireText := uniteValidLines(lines)
	all := abbreviationPattern.FindAllString(entireText, -1)
	filtered := make([]string, 0, len(all))
	for _, abbreviation := range all {
		if strings.HasSuffix(abbreviation, "s") {
			abbreviation = abbreviation[:len(abbreviation)-1]
		}
		filtered = append(filtered, abbreviation)
	}

	seen := map[string]bool{}
	var found []string
	for _, abbreviation := range filtered {
		if seen[abbreviation] {
			continue
		}
		seen[abbreviation] = true
		isKnown := contains(elements, abbreviation) ||
			contains(exceptions, abbreviation) ||
			contains(units, abbreviation)
		if isKnown {
			continue
		}
		occurrence := countString(filtered, abbreviation)
		if occurrence > 0 && occurrence < 5 {
			found = append(found, abbreviation)
		}
	}
	return symbolGroupAdvice(found,
		"The abbreviation %s occurs only a few times. Since abbreviations are hard to decrypt, just spell it out each time. It is easier to read a few words than to search for meanings of abbreviations.",
		"The abbreviations %s occur only a few times each. Since abbreviations are hard to decrypt, just spell them out each time. It is easier to read a few words than to search for meanings of abbreviations.")
}

// symbolGroupAdvice builds the singular or plural advice for symbols and abbreviations.
func symbolGroupAdvice(found []string, singular, plural string) []string {
	if len(found) == 0 {
		return nil
	}
	if len(found) == 1 {
		return []string{fmt.Sprintf(singular, found[0])}
	}
	last := found[len(found)-1]
	output := found[0]
	for _, name := range found[1 : len(found)-1] {
		output += ", " + name
	}
	output += ", and " + last
	return []string{fmt.Sprintf(plural, output)}
}

func countString(list []string, target string) int {
	count := 0
	for _, item := range list {
		if item == target {
			count++
		}
	}
	return count
}

func checkInConclusions(line string, index int, lines []string) []string {
	if !strings.Contains(line, "In conclusion") {
		return nil
	}
	previous := lineAt(lines, index-1)
	twoBack := lineAt(lines, index-2)
	if strings.Contains(previous, "Conclusion") || strings.Contains(twoBack, "Conclusion") {
		return []string{fmt.Sprintf("Line %d. This section seems to be already titled \"Conclusions\", thus you may omit \"In conclusion\" at the beginning.", index+1)}
	}
	return nil
}

// lineAt mimics Python negative indexing on the text slice.
func lineAt(lines []string, index int) string {
	if len(lines) == 0 {
		return ""
	}
	for index < 0 {
		index += len(lines)
	}
	if index >= len(lines) {
		return ""
	}
	return lines[index]
}

func checkBritishSpelling(line string, index int, english string) []string {
	var mistakes []string
	for _, entry := range britishSpelling {
		switch english {
		case "american":
			if strings.Contains(line, entry.Pattern) {
				mistakes = append(mistakes, fmt.Sprintf("Line %d. In American English, word \"%s\" is spelled as \"%s\".", index+1, entry.Pattern, entry.Advice))
			}
		case "british":
			if strings.Contains(line, entry.Advice) {
				mistakes = append(mistakes, fmt.Sprintf("Line %d. In British English, word \"%s\" is spelled as \"%s\".", index+1, entry.Advice, entry.Pattern))
			}
		}
	}
	return mistakes
}

func checkOvercitation(line string, index int) []string {
	var mistakes []string
	for _, citation := range citationPattern.FindAllString(line, -1) {
		numberOfReferences := len(strings.Split(citation, ","))
		if numberOfReferences > 4 {
			mistakes = append(mistakes, fmt.Sprintf("Line %d. There are %d references in one place. Bloated references neither make the statement stronger nor help the reader. Consider reducing citations or just citing one review instead.", index, numberOfReferences))
		}
	}
	return mistakes
}

func introPatterns(lines []string) []string {
	var mistakes []string
	entireText := uniteValidLines(lines)
	totalWords := len(strings.Split(entireText, " "))
	if totalWords == 0 {
		return nil
	}
	for _, entry := range overusedIntro {
		occurrence := strings.Count(entireText, entry.Pattern)
		percentage := float64(occurrence) / float64(totalWords)
		needsComma := percentage > 0.0012 && percentage < 0.002 && occurrence > 1
		tooOften := percentage > 0.002 && occurrence > 1
		if needsComma {
			mistakes = append(mistakes, fmt.Sprintf("Sentences often start with \"%s\". Try alternatives like \"%s\".", entry.Pattern, entry.Advice))
		}
		if tooOften {
			mistakes = append(mistakes, fmt.Sprintf("Sentences start with \"%s\" too often. Try alternatives like \"%s\".", entry.Pattern, entry.Advice))
		}
	}
	return mistakes
}

func checkRedundancy(line string, index int) []string {
	var mistakes []string
	for _, entry := range redundant {
		if strings.Contains(line, entry.Pattern) {
			mistakes = append(mistakes, fmt.Sprintf("Line %d. Replace likely redundant \"%s\" with just \"%s\".", index+1, entry.Pattern, entry.Advice))
		}
	}
	return mistakes
}

func checkNegatives(line string, index int) []string {
	var mistakes []string
	for _, entry := range negatives {
		if strings.Contains(line, entry.Pattern) {
			mistakes = append(mistakes, fmt.Sprintf("Line %d. Replace negative \"%s\" with a more positive \"%s\".", index+1, entry.Pattern, entry.Advice))
		}
	}
	return mistakes
}

func removeLatexSyntax(line string) string {
	for _, pattern := range latexStripPatterns {
		line = pattern.ReplaceAllString(line, "")
	}
	return line
}

func checkSentenceLength(line string, index int) []string {
	cleaned := removeLatexSyntax(line)
	for _, sentence := range strings.Split(cleaned, ".") {
		if utf8.RuneCountInString(sentence) > 240 {
			return []string{fmt.Sprintf("Line %d. The sentence seems to be too long. Consider shortening or splitting it in two.", index+1)}
		}
	}
	return nil
}

func isLatexText(lines []string) bool {
	entireText := uniteValidLines(lines)
	return strings.Contains(entireText, `\begin{document}`) ||
		strings.Contains(entireText, `\documentclass`)
}

func checkAbsolutes(line string, index int) []string {
	var mistakes []string
	for num, entry := range absolutes {
		if !strings.Contains(line, entry.Pattern) {
			continue
		}
		isException := false
		for _, exception := range absolutesExceptions[num] {
			if strings.Contains(line, exception) {
				isException = true
				break
			}
		}
		if !isException {
			mistakes = append(mistakes, fmt.Sprintf("Line %d. %s", index+1, entry.Advice))
		}
	}
	return mistakes
}

func checkComparingAbsolutes(line string, index int) []string {
	var mistakes []string
	matches := comparingAbsolutesPattern.FindAllString(line, -1)
	for _, phrase := range matches {
		words := strings.Split(phrase, " ")
		absolute := words[len(words)-1]
		mistakes = append(mistakes, fmt.Sprintf("Line %d. In \"%s\" comprative degree is applied to an absolute. Usually, it is either %s or not.", index+1, phrase, absolute))
	}
	return mistakes
}

func checkNumberOfTimes(line string, index int) []string {
	var mistakes []string

	for _, phrase := range timesGroupPattern.FindAllString(line, -1) {
		parts := strings.Split(phrase, " of ")
		if len(parts) != 2 {
			continue
		}
		corrected := parts[0][:len(parts[0])-1] + " " + parts[1]
		mistakes = append(mistakes, fmt.Sprintf("Line %d. Consider replacing \"%s\" with \"a few %s\".", index+1, phrase, corrected))
	}

	for _, phrase := range quantityGroupPattern.FindAllString(line, -1) {
		parts := strings.Split(phrase, " ")
		if len(parts) != 2 {
			continue
		}
		corrected := parts[0][:len(parts[0])-1] + " " + parts[1]
		mistakes = append(mistakes, fmt.Sprintf("Line %d. Replace \"%s\" with \"a %s\".", index+1, phrase, corrected))
	}
	return mistakes
}

func checkLawNames(line string, index int) []string {
	var mistakes []string
	for _, match := range lawNamePattern.FindAllStringSubmatch(line, -1) {
		mistakes = append(mistakes, fmt.Sprintf("Line %d. In \"%s\" probably no article \"the\" is needed.", index+1, match[1]))
	}
	return mistakes
}

func checkExtremeQuantities(line string, index int) []string {
	var mistakes []string
	for _, match := range highLowPattern.FindAllStringSubmatch(line, -1) {
		mistakes = append(mistakes, fmt.Sprintf("Line %d. Usually \"%s\" is high/low rather than \"%s\".", index+1, match[2], match[1]))
	}
	for _, match := range longShortPattern.FindAllStringSubmatch(line, -1) {
		mistakes = append(mistakes, fmt.Sprintf("Line %d. Usually \"%s\" is long/short rather than \"%s\".", index+1, match[2], match[1]))
	}
	for _, match := range wideNarrowPattern.FindAllStringSubmatch(line, -1) {
		mistakes = append(mistakes, fmt.Sprintf("Line %d. Usually \"%s\" is wide/narrow rather than \"%s\".", index+1, match[2], match[1]))
	}
	return mistakes
}

func checkCliches(line string, index int) []string {
	var mistakes []string
	for _, phrase := range cliches {
		if strings.Contains(line, phrase) {
			mistakes = append(mistakes, fmt.Sprintf("Line %d. The phrase \"%s\" is considered a cliché and should be avoided.", index+1, phrase))
		}
	}
	return mistakes
}

func checkNumbersWithS(line string, index int) []string {
	if numbersWithSPattern.MatchString(line) {
		return []string{fmt.Sprintf("Line %d. Placing 's after a number might be a mistake. For example, these were 2000s with three 0s, and number 0's influence on 2000s' days was clear.", index+1)}
	}
	return nil
}

func difficultWords(lines []string) []string {
	entireText := uniteValidLines(lines)
	var found []string
	for _, entry := range complexWords {
		if strings.Contains(entireText, entry.Pattern) {
			found = append(found, entry.Pattern)
		}
	}
	if len(found) == 0 {
		return nil
	}
	var errors, synonyms string
	for _, word := range found {
		errors += fmt.Sprintf("\"%s\", ", word)
		synonyms += fmt.Sprintf("\"%s\", ", complexWordsAdvice(word))
	}
	errors = strings.TrimSuffix(errors, ", ")
	synonyms = strings.TrimSuffix(synonyms, ", ")
	return []string{fmt.Sprintf("You used some difficult words like %s. Try using simple synonyms, like %s because most readers of scientific papers are not native English speakers.", errors, synonyms)}
}

func complexWordsAdvice(word string) string {
	for _, entry := range complexWords {
		if entry.Pattern == word {
			return entry.Advice
		}
	}
	return ""
}

func abstractLength(lines []string) []string {
	abstract := extractAbstract(lines)
	words := len(strings.Fields(abstract))
	symbols := utf8.RuneCountInString(abstract)
	if symbols <= 1 {
		return nil
	}
	if words > 150 {
		return []string{fmt.Sprintf("Your abstract has %d words or %d characters. Many journals limit abstracts by 150 words only. Check if this is within limitations of your journal.", words, symbols)}
	}
	if words < 50 {
		return []string{fmt.Sprintf("Your abstract has only %d words or %d characters. Seems a bit short.", words, symbols)}
	}
	return []string{fmt.Sprintf("Your abstract has %d words or %d characters. It seems fine, but double-check if this is within limitations of your journal.", words, symbols)}
}

func extractAbstract(lines []string) string {
	entireText := uniteValidLines(lines)
	const marker = "+++"
	parts := strings.Split(strings.ReplaceAll(entireText, "begin{abstract", marker), marker)
	if len(parts) > 1 {
		endParts := strings.Split(strings.ReplaceAll(parts[1], "end{abstract", marker), marker)
		if len(endParts) > 0 {
			abstract := []rune(endParts[0])
			if len(abstract) > 2 {
				return string(abstract[1 : len(abstract)-1])
			}
			return ""
		}
	}
	for _, line := range lines {
		if runes := []rune(line); strings.Contains(line, "abstract{") && len(runes) > 10 {
			return string(runes[9 : len(runes)-1])
		}
	}
	return ""
}

func titleLength(lines []string) []string {
	title := ""
	for _, line := range lines {
		if runes := []rune(line); strings.Contains(line, "title{") && len(runes) > 7 {
			title = string(runes[6 : len(runes)-1])
		}
	}
	words := len(strings.Fields(title))
	if words > 15 {
		symbols := utf8.RuneCountInString(title)
		return []string{fmt.Sprintf("Your title has %d words or %d characters. Consider making it shorter. Some journals limit the title by 15 words only.", words, symbols)}
	}
	return nil
}

func references(lines []string) []string {
	entireText := uniteValidLines(lines)
	allCitations := citationWithoutSlashPattern.FindAllString(entireText, -1)
	var refs []string
	seen := map[string]bool{}
	for _, citation := range allCitations {
		for _, reference := range strings.Split(citation, ",") {
			reference = strings.TrimPrefix(reference, "cite{")
			reference = strings.ReplaceAll(reference, "}", "")
			reference = strings.ReplaceAll(reference, " ", "")
			if !seen[reference] {
				seen[reference] = true
				refs = append(refs, reference)
			}
		}
	}
	if len(refs) == 0 {
		return nil
	}

	var years []int
	for _, ref := range refs {
		year, ok := firstYear(ref)
		if !ok {
			years = nil
			break
		}
		years = append(years, year)
	}

	var mistakes []string
	if len(years) > 0 {
		thisYear := time.Now().Year()
		oldCount := 0
		veryOldCount := 0
		for _, year := range years {
			age := thisYear - year
			if age > 10 {
				veryOldCount++
			}
			if age > 5 {
				oldCount++
			}
		}
		olderThanFive := 100 * oldCount / len(years)
		olderThanTen := 100 * veryOldCount / len(years)
		if olderThanFive > 50 || olderThanTen > 20 {
			mistakes = append(mistakes, fmt.Sprintf("Looks like %d%% of your references are older than five years and %d%% are even older than ten years. Mostly old references might signal poor actuality of your work to journal editors. Try to use newer references.", olderThanFive, olderThanTen))
		}
		if len(refs) > 50 {
			mistakes = append(mistakes, fmt.Sprintf("You have %d references, while most journals allow maximum of 50. Check the guidelines to see how many your journal allows.", len(refs)))
		}

		selfCitations := countSelfCitations(entireText, refs)
		selfPercentage := 100 * selfCitations / len(refs)
		if selfPercentage > 0 && selfPercentage < 20 {
			mistakes = append(mistakes, fmt.Sprintf("At least %d out of %d references seems to be self-citations. This is acceptable, but keep it in check.", selfCitations, len(refs)))
		}
		if selfPercentage >= 20 {
			mistakes = append(mistakes, fmt.Sprintf("At least %d out of %d references seems to be self-citations. Consider if you need so many self-references, it might not look good.", selfCitations, len(refs)))
		}
	}
	return mistakes
}

func firstYear(text string) (int, bool) {
	digits := digitsPattern.FindString(text)
	if len(digits) != 4 {
		return 0, false
	}
	year := 0
	for _, digit := range digits {
		year = year*10 + int(digit-'0')
	}
	return year, true
}

func countSelfCitations(entireText string, refs []string) int {
	var names []string
	for _, authorLine := range authorPattern.FindAllString(entireText, -1) {
		cleaned := authorPrefixPattern.ReplaceAllString(authorLine, "")
		for _, author := range strings.Split(cleaned, ",") {
			for _, name := range strings.Split(author, " ") {
				name = strings.ReplaceAll(name, "}", "")
				name = strings.ReplaceAll(name, " ", "")
				if name != "" {
					names = append(names, name)
				}
			}
		}
	}
	selfCitations := 0
	for _, name := range names {
		for _, ref := range refs {
			if strings.Contains(strings.ToUpper(ref), strings.ToUpper(name)) {
				selfCitations++
			}
		}
	}
	return selfCitations
}

func latexBestPractices(lines []string) []string {
	dotsInLine := 0
	usefulLines := 0
	for _, line := range lines {
		if isValidLine(line) {
			cleaned := removeLatexSyntax(line)
			dotsInLine += strings.Count(cleaned, ".")
			usefulLines++
		}
	}
	if usefulLines > 0 && float64(dotsInLine)/float64(usefulLines) > 1.2 {
		return []string{"In LaTeX, it is considered a best practice to start each sentence from a new line."}
	}
	return nil
}

var (
	abbreviationPattern         = regexp.MustCompile(`\b(?:[A-Z][a-z]?){2,}`)
	citationPattern             = regexp.MustCompile(`\\cite{[^}]+}`)
	citationWithoutSlashPattern = regexp.MustCompile(`cite\{[^}]+\}`)
	numbersWithSPattern         = regexp.MustCompile(`\d's`)
	lawNamePattern              = regexp.MustCompile(`((T|t)he [^ ]*'s (law|distribution|equation|formula|wavelength|rule|limit|theory|radiation))`)
	highLowPattern              = regexp.MustCompile(`(big|large|small) ((conductivity|conductance|resistance|diffusivity)|(thermal|electrical|interface|boundary) (conductivity|conductance|resistance|resistivity|diffusivity)|frequency|value|temperature|concentration|pressure|altitude)`)
	longShortPattern            = regexp.MustCompile(`(big|large|small) (wavelength|lifespan|length|period|time frame|time period|distance|path|mean free path|MFP)`)
	wideNarrowPattern           = regexp.MustCompile(`(big|large|small) (range|spectrum)`)
	comparingAbsolutesPattern   = regexp.MustCompile(`((a little( bit)?|almost|astonishingly|completely|exceedingly|extremely|highly|incredibly|more than|nearly|partly|partially|quite|somewhat|totally|unbelievably|very) (dead|disappeared|false|gone|illegal|infinite|invaluable|legal|perfect|pervasive|pregnant|professional|true|whole|vanished))`)
	timesGroupPattern           = regexp.MustCompile(`((millions|hundreds|thousands|dozens) of (times|samples))`)
	quantityGroupPattern        = regexp.MustCompile(`((millions|hundreds|thousands|dozens) (times|microns|micrometers|meters|hours|people|years))`)
	digitsPattern               = regexp.MustCompile(`\d\d\d\d`)
	authorPattern               = regexp.MustCompile(`\\author[\[\]abcdefg\* ,\d]*{[^}]+}`)
	authorPrefixPattern         = regexp.MustCompile(`\\author[\[\]abcdefg,\d]*{`)
	latexStripPatterns          = []*regexp.Regexp{
		regexp.MustCompile(`Fig\.`),
		regexp.MustCompile(`Figs\.`),
		regexp.MustCompile(`Eq\.`),
		regexp.MustCompile(`i\.e\.`),
		regexp.MustCompile(`et al\.`),
		regexp.MustCompile(`e\.g\.`),
		regexp.MustCompile(`vs\.`),
		regexp.MustCompile(`a\.k\.a\.`),
		regexp.MustCompile(`\d.\d`),
		regexp.MustCompile(`\.[^ ]`),
		regexp.MustCompile(`\\cite{[^}]+}`),
		regexp.MustCompile(`\\ref{[^}]+}`),
		regexp.MustCompile(`\$[^\$]+\$`),
	}
)
