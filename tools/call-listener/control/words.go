// serves: F60

package control

import (
	"slices"
	"strconv"
	"strings"
)

// The word lists hold English and German, folded (fold).

// referenceWords stand before the number of an item.
func referenceWords() []string { return []string{"comment", "item", "point", "kommentar", "punkt"} }

// issueWords stand before the number of an issue. That is an ID, and no place in the list.
func issueWords() []string { return []string{"issue", "ticket"} }

// refers says whether the word stands before the name of an item.
func refers(w string) bool {
	return slices.Contains(referenceWords(), w) || slices.Contains(issueWords(), w)
}

// isPoint says whether the word is "point": it stands before the number of an item, and in a number that is spoken.
func isPoint(w string) bool { return w == "point" || w == "punkt" }

// pointed says whether "point" names no item after the word before it: "at this point one could". Any other word names one there:
// "I think that comment two can go".
func pointed(before, ref string) bool {
	return isPoint(ref) &&
		slices.Contains([]string{"this", "that", "some", "any", "dieser", "diesem", "diesen", "jeder", "jedem", "jeden"}, before)
}

// number gives the number that the word is, 0 for none.
func number(w string) int {
	if n, err := strconv.Atoi(w); err == nil {
		return n
	}
	for _, list := range []string{"one two three four five six seven eight nine ten", "eins zwei drei vier fuenf sechs sieben acht neun zehn"} {
		if i := slices.Index(strings.Fields(list), w); i >= 0 {
			return i + 1
		}
	}
	return 0
}

// stopWords are in every talk and say nothing of its matter.
func stopWords() []string {
	return strings.Fields(`about after all also and any are because been before but can could did does for from get had has have
her here him his how into its just let like more most much not now off one only other our out over say she should some such
than that the their them then there these they this those too use very was way well were what when where which while who why
will with would yes you your comment item point okay think
aber alle als also auch auf aus bei bin bis bitte das dass dem den denn der des die dies diese doch dort durch ein eine einem
einen einer eines er es fuer gar ganz genau habe haben hat hier ich ihr immer ist jetzt kann kein keine man mal mehr mit nach
nicht noch nur ob oder ohne schon sehr sein sich sie sind soll sollte ueber und uns unter vom von vor war was weil wenn wer wie
wir wird wurde zum zur kommentar punkt glaube`)
}
