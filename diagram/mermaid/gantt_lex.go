package mermaid

import "strings"

// The gantt lexer is gantt.jison's rule table, in the file's order, over the
// scanner of scan.go. The grammar says `case-insensitive`, so every rule is
// compiled that way; the states declared with `%x` are exclusive (a rule with
// no condition applies in the initial state only), and jison takes the first
// rule that matches, not the longest. A few things follow from that and are
// kept:
//
//   - `[^\}]\%\%*[^\n]*` is the second comment rule and it matches any one
//     character before a `%`, a line break included, so a comment line takes
//     the line break before it and no newline token is made;
//   - a keyword needs no word boundary (`weekday mondayX` is the weekday and
//     then a stray `X`), and the space after a keyword is `\s`, which is a line
//     break too (`title` at the end of a line takes the next line as its text);
//   - a task is `taskTxt taskData`: any text up to a colon, then the colon and
//     any text up to `#`, `;` or the end of the line, so a `%%` comment after a
//     task is part of its data.
//
// Tokens are made here that the grammar does not have: the characters the
// lexer's actions consume without returning a token, `accDescr {` and `}`
// (gtAccOpen, gtAccClose), the keywords `click`, `href "` and `call` and the
// closing quote and parentheses of the click forms (gtClickKw, gtHrefKw,
// gtHrefClose, gtCallKw, gtCallOpen, gtCallClose, gtCallEmpty). They tell a
// statement where it starts and ends, and the parser ignores their text.

const (
	gtGantt = iota + 1
	gtDateFormat
	gtInclusiveEndDates
	gtTopAxis
	gtAxisFormat
	gtTickInterval
	gtIncludes
	gtExcludes
	gtTodayMarker
	gtWeekday
	gtWeekend
	gtDate
	gtTitle
	gtAccDescription
	gtSection
	gtTaskTxt
	gtTaskData
	gtColon
	gtInvalid
	gtNL
	gtClick
	gtHref
	gtCallbackName
	gtCallbackArgs
	gtAccTitle
	gtAccTitleVal
	gtAccDescr
	gtAccDescrVal
	gtAccDescrML
	gtAccOpen
	gtAccClose
	gtOpenDirective
	gtClickKw
	gtHrefKw
	gtHrefClose
	gtCallKw
	gtCallOpen
	gtCallClose
	gtCallEmpty
)

// Start conditions of gantt.jison.
const (
	gsInit = iota
	gsClick
	gsHref
	gsCallbackName
	gsCallbackArgs
	gsAccTitle
	gsAccDescr
	gsAccDescrML
)

func gEmit(kind int) func(*scanner, *string) int {
	return func(*scanner, *string) int { return kind }
}

func gPushEmit(state, kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.push(state); return kind }
}

func gPopEmit(kind int) func(*scanner, *string) int {
	return func(sc *scanner, _ *string) int { sc.pop(); return kind }
}

func gSkip(*scanner, *string) int { return tkNone }

// gCI compiles a case-insensitive pattern anchored at the start, `\s` meaning
// JavaScript's.
func gCI(pattern string) func(string) int { return jsRe(`(?i:` + pattern + `)`) }

// gWeekdayValue is the day a `weekday` or `weekend` token names, lower case.
func gWeekdayValue(text string) string {
	f := strings.Fields(text)
	return strings.ToLower(f[len(f)-1])
}

// gComment2 is `[^\}]\%\%*[^\n]*`: one character that is not a closing brace
// (a line break too), a `%`, more `%`, and the rest of the line.
func gComment2(rest string) int {
	n := oneRune(rest)
	if n == 0 || rest[0] == '}' || !strings.HasPrefix(rest[n:], "%") {
		return -1
	}
	return n + 1 + toEOL(rest[n+1:])
}

// gComment3 is `\%\%*[^\n]*[\n]*`.
func gComment3(rest string) int {
	if !strings.HasPrefix(rest, "%") {
		return -1
	}
	n := 1 + toEOL(rest[1:])
	for n < len(rest) && rest[n] == '\n' {
		n++
	}
	return n
}

var ganttRules = []scanRule{
	{states: in(gsInit), match: lit("%%{"), act: gEmit(gtOpenDirective)},

	{states: in(gsInit), match: gCI(`accTitle\s*:\s*`), act: gPushEmit(gsAccTitle, gtAccTitle)},
	{states: in(gsAccTitle), match: xUntilNL, zeroOK: true, act: gPopEmit(gtAccTitleVal)},
	{states: in(gsInit), match: gCI(`accDescr\s*:\s*`), act: gPushEmit(gsAccDescr, gtAccDescr)},
	{states: in(gsAccDescr), match: xUntilNL, zeroOK: true, act: gPopEmit(gtAccDescrVal)},
	{states: in(gsInit), match: gCI(`accDescr\s*\{\s*`), act: gPushEmit(gsAccDescrML, gtAccOpen)},
	{states: in(gsAccDescrML), match: lit("}"), act: gPopEmit(gtAccClose)},
	{states: in(gsAccDescrML), match: xNotBrace, act: gEmit(gtAccDescrML)},

	{states: in(gsInit), match: xComment1, act: gSkip},
	{states: in(gsInit), match: gComment2, act: gSkip},
	{states: in(gsInit), match: gComment3, act: gSkip},

	{states: in(gsInit), match: gCI(`[\n]+`), act: gEmit(gtNL)},
	{states: in(gsInit), match: gCI(`\s+`), act: gSkip},

	{states: in(gsInit), match: gCI(`href\s+"`), act: gPushEmit(gsHref, gtHrefKw)},
	{states: in(gsHref), match: lit(`"`), act: gPopEmit(gtHrefClose)},
	{states: in(gsHref), match: xNotQuote, act: gEmit(gtHref)},

	{states: in(gsInit), match: gCI(`call\s+`), act: gPushEmit(gsCallbackName, gtCallKw)},
	{states: in(gsCallbackName), match: gCI(`\(\s*\)`), act: gPopEmit(gtCallEmpty)},
	{states: in(gsCallbackName), match: lit("("), act: func(sc *scanner, _ *string) int { sc.pop(); sc.push(gsCallbackArgs); return gtCallOpen }},
	{states: in(gsCallbackName), match: func(rest string) int {
		if i := strings.IndexByte(rest, '('); i >= 0 {
			return i
		}
		return len(rest)
	}, act: gEmit(gtCallbackName)},
	{states: in(gsCallbackArgs), match: lit(")"), act: gPopEmit(gtCallClose)},
	{states: in(gsCallbackArgs), match: func(rest string) int {
		if i := strings.IndexByte(rest, ')'); i >= 0 {
			return i
		}
		return len(rest)
	}, act: gEmit(gtCallbackArgs)},

	{states: in(gsInit), match: gCI(`click\s+`), act: gPushEmit(gsClick, gtClickKw)},
	{states: in(gsClick), match: jsRe(`[` + jsSpace + `\n]`), act: func(sc *scanner, _ *string) int { sc.pop(); return tkNone }},
	{states: in(gsClick), match: jsRe(`[^` + jsSpace + `\n]*`), zeroOK: true, act: gEmit(gtClick)},

	{states: in(gsInit), match: gCI(`gantt`), act: gEmit(gtGantt)},
	{states: in(gsInit), match: gCI(`dateFormat\s[^#\n;]+`), act: gEmit(gtDateFormat)},
	{states: in(gsInit), match: gCI(`inclusiveEndDates`), act: gEmit(gtInclusiveEndDates)},
	{states: in(gsInit), match: gCI(`topAxis`), act: gEmit(gtTopAxis)},
	{states: in(gsInit), match: gCI(`axisFormat\s[^#\n;]+`), act: gEmit(gtAxisFormat)},
	{states: in(gsInit), match: gCI(`tickInterval\s[^#\n;]+`), act: gEmit(gtTickInterval)},
	{states: in(gsInit), match: gCI(`includes\s[^#\n;]+`), act: gEmit(gtIncludes)},
	{states: in(gsInit), match: gCI(`excludes\s[^#\n;]+`), act: gEmit(gtExcludes)},
	{states: in(gsInit), match: gCI(`todayMarker\s[^\n;]+`), act: gEmit(gtTodayMarker)},
	{states: in(gsInit), match: gCI(`weekday\s+(?:monday|tuesday|wednesday|thursday|friday|saturday|sunday)`), act: gEmit(gtWeekday)},
	{states: in(gsInit), match: gCI(`weekend\s+(?:friday|saturday)`), act: gEmit(gtWeekend)},
	{states: in(gsInit), match: gCI(`\d\d\d\d-\d\d-\d\d`), act: gEmit(gtDate)},
	{states: in(gsInit), match: gCI(`title\s[^\n]+`), act: gEmit(gtTitle)},
	{states: in(gsInit), match: gCI(`accDescription\s[^#\n;]+`), act: gEmit(gtAccDescription)},
	{states: in(gsInit), match: gCI(`section\s[^\n]+`), act: gEmit(gtSection)},
	{states: in(gsInit), match: gCI(`[^:\n]+`), act: gEmit(gtTaskTxt)},
	{states: in(gsInit), match: gCI(`:[^#\n;]+`), act: gEmit(gtTaskData)},
	{states: in(gsInit), match: lit(":"), act: gEmit(gtColon)},
	{states: in(gsInit), match: oneRune, act: gEmit(gtInvalid)},
}
