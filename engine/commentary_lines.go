package engine

import (
	"hash/fnv"
	"strings"
)

type voice struct{ last map[string]int }

func (v *voice) pick(id, about string, lines []string) string {
	if v.last == nil {
		v.last = map[string]int{}
	}
	sum := fnv.New32a()
	sum.Write([]byte(id + about))
	at := int(sum.Sum32() % uint32(len(lines)))
	if was, ok := v.last[about]; ok && was == at && len(lines) > 1 {
		at = (at + 1) % len(lines)
	}
	v.last[about] = at
	return lines[at]
}

func (v *voice) say(id, about string, lines []string, facts ...string) string {
	return strings.NewReplacer(facts...).Replace(v.pick(id, about, lines))
}

var invited = map[int][]string{
	1: {"{P}", "{P}, and {B} is up on the toes", "Dug in{L}", "{P}. No hiding from that", "{P}"},
	2: {"{P}", "Hits the deck{L}", "{P}, just enough room to swing", "{P}"},
	3: {"{P}", "{P}. Not much wrong with the ball", "Lands on a length{L}", "{P}, and {B} takes it on", "{P}"},
	4: {"{P}", "Pitched up{L}", "{P}, right in the arc", "{P}, and the invitation is accepted", "{P}"},
	5: {"{P}", "Goes for the yorker{L}", "{P}, so nearly the perfect ball", "Right up there{L}", "{P}"},
	6: {"{P}", "{P}. Thank you very much", "Misses the length, full on the bat{L}", "{P}, and that is a gift", "{P}"},
}

var fours = []string{
	"{B} {S} it{G} for four!",
	"{B} {S} it{G}, and that is four all day long!",
	"{B} {S} it{G} for four. You can stop running now!",
	"{B} {S} it{G} for four. Placement over power!",
	"{B} {S} it{G}. Four, and the bat made a lovely sound!",
	"{B} {S} it{G} for four. Go and fetch it from the rope!",
	"{B} {S} it{G} for four. A shot to sit up for!",
	"{B} {S} it{G}. Four runs, and it never looked like anything else!",
	"{B} {S} it{G} for four. That is how you find a gap!",
	"{B} {S} it{G} for four. The hands did all the talking!",
	"{B} {S} it{G}. Four! Simple game, when you play it like that!",
	"{B} {S} it{G} for four. Oh, that is delicious!",
}

var sixes = []string{
	"{B} {S} it{G} for six!",
	"{B} {S} it{G}. Up, up and away for six!",
	"{B} {S} it{G} for six. Somebody fetch another ball!",
	"{B} {S} it{G}. That is six, and it is enormous!",
	"{B} {S} it{G} for six. The rope was never in the conversation!",
	"{B} {S} it{G}. Six! Clean as a whistle!",
	"{B} {S} it{G} for six. No fielder can help you up there!",
	"{B} {S} it{G}. Six runs, and the bowler can only watch!",
	"{B} {S} it{G} for six. Hit it, hold the pose!",
	"{B} {S} it{G}. Six! That one has gone on a journey!",
	"{B} {S} it{G} for six. Pure, clean, gone!",
}

var singles = []string{
	"{D}{G} for one",
	"{D}{G}, and they stroll the single",
	"{D}{G}, one more to the total",
	"{D}{G}, and that brings a single",
	"{D}{G}, just the one",
	"{D}{G}. One run, and the strike turns over",
}

var twos = []string{
	"{D}{G} for two",
	"{D}{G}, and they come back for the second",
	"{D}{G}. Two of them, well run",
	"{D}{G}, turn and go again, two runs",
}

var threes = []string{
	"{D}{G} for three",
	"{D}{G}. Three runs, and that is all legs",
	"{D}{G}, and they push hard for a third",
}

var others = []string{"{D}{G} for {N}", "{D}{G}, and they run {N}"}

var dots = map[int][]string{
	0: {"No run", "Dot ball", "Nothing off that one", "{W} wins that little battle", "Nothing doing", "Quiet one. No run"},
	1: {"{P}, no run", "{P}, and {B} lets the moment pass", "Banged in{L}, nothing off it", "{P}. That will keep you honest"},
	2: {"{P}, no run", "{P}, and there is no way through", "Hits the deck{L}, no run", "{P}. Hard to get away from there"},
	3: {"{P}, no run", "{P}. That is the area, right there", "On the money{L}, no run", "{P}. Good ball, and it gets respect", "{P}, nothing on offer", "On a length{L}. Ask the same question again"},
	4: {"{P}, no run", "Pitched up{L}, no reward this time", "Up there{L}, no run"},
	5: {"{P}, dug out", "{P}, and {B} jams the bat down just in time", "Right in the blockhole{L}, dug out", "{P}. That is a beauty, and it is kept out"},
	6: {"{P}, no run", "{P}, and that is one that got away", "{P}. {B} will want that one back"},
}

var wides = []string{
	"Wide{L}",
	"Too far{L}, and that is a wide",
	"Wide{L}. {W} will have to bowl that again",
	"Loses the line{L}, wide called",
	"Arms out goes the umpire. Wide{L}",
}

var byes = []string{
	"Past the bat for {N}",
	"Past everybody, and they pinch {N}",
	"No bat on that, but they run {N}",
}

var legByes = []string{
	"Off the pads for {N}",
	"Clips the pads, and they sneak {N}",
	"Pad, not bat, and it brings {N}",
}

var bowleds = []string{
	"Bowled! {W} goes right through {O}",
	"{O} is bowled! There is no sweeter sound for a bowler",
	"Hear that? {O} is bowled",
	"Knocked over! {O} is bowled, and {W} is off and running",
	"{O} is bowled! Look at the stumps, not the scoreboard",
	"Bowled! {O} has to go, and {W} knew it straight away",
}

var lbws = []string{
	"Up goes the finger! {O} is lbw",
	"Trapped in front! {O} is out lbw",
	"Big shout, and it is given! {O} is lbw to {W}",
	"That is lbw! {O} missed it, {W} did not",
}

var caughts = []string{
	"In the air, and taken! {C}",
	"Up it goes, and down it comes into safe hands! {C}",
	"Gone! {C}",
	"Hit in the air, and that is the end of that! {C}",
	"{C}! Held on to, and don't they know it",
	"{C}! Catches change games",
}

var returned = []string{
	"Caught and bowled! {W} does the whole job alone, and {O} has to go",
	"Straight back, and taken! {O} is caught and bowled",
	"{O} is caught and bowled! What reactions from {W}",
}

var stumpeds = []string{
	"Out of the crease, and gone! {C}",
	"Quick hands behind the stumps! {C}",
	"{C}! Blink and you missed it",
}

var runOuts = []string{
	"Trouble, and it is out! {C}",
	"Short of the crease! {C}",
	"Direct route to the pavilion! {C}",
}

var hitWickets = []string{
	"Oh no! {O} has hit the stumps. Out, hit wicket",
	"{O} is out hit wicket! A cruel way to go",
}

var otherOuts = []string{"Gone! {C}", "{C}! That is a big moment"}

var dropsBy = map[string][]string{
	"catch":    {"Dropped{by}! {B} gets another life", "Down it goes{by}. {B} will not need telling twice", "It is in, and it is out{by}. {B} lives on"},
	"run_out":  {"A chance for the run out goes begging{by}. {B} gets home", "{B} would have been gone! Run out missed{by}"},
	"stumping": {"Stumping missed{by}. {B} scrambles back", "{B} was out of the ground! Stumping missed{by}"},
	"misfield": {"Misfield{by}. They will not like that one", "Through the hands{by}. A misfield"},
}

var arrivals = []string{
	"{X} walks out to the middle",
	"In comes {X}. Take guard, look around, breathe",
	"{X} is the new batter",
	"Here is {X}. The stage is yours",
	"{X} makes the long walk in",
}

var spells = []string{
	"{X} has the ball",
	"Over to {X}",
	"{X} marks out the run-up",
	"The ball goes to {X}",
	"{X} to bowl. New over, new questions",
}

var firstStarts = []string{
	"Here we go! {T} to bat",
	"Settle in. {T} are batting",
	"The umpires are ready, so are we. {T} to bat",
}

var chaseStarts = []string{
	"The chase is on. {T} need {N} to win",
	"{N} to win. {T} know exactly what is asked of them",
	"Game on again. {T} chase {N}",
}

var ends = []string{
	"That is the innings. {T} finish on {N}",
	"All done with the bat. {T} close on {N}",
	"{T} end on {N}. Time to catch our breath",
}

var farewells = []string{
	"{O} goes for {R} off {b}.",
	"{R} off {b} for {O}.",
	"{O} walks off with {R} from {b}.",
}

var bigFarewells = []string{
	"{R} off {b} from {O}, and that is worth a hand.",
	"The big one! {O} goes for {R} off {b}.",
	"{O} made {R} off {b}. This opens the door.",
}

var ducks = []string{
	"No runs for {O} today. It happens to the best of them.",
	"{O} goes without scoring. There will be other days.",
}

var fifties = []string{
	"{R} up for {O}, off {b}. Raise that bat!",
	"That is {R} for {O}. {b}, and every run earned.",
	"{R} for {O} from {b}. Take a bow!",
}

var teamFifties = []string{
	"{R} up for {T}.",
	"{T} go past {R}.",
	"That brings up {R} for {T}.",
}

var hauls = []string{
	"That is {N} wickets for {O}. What a spell!",
	"{N} for {O}, and still hungry.",
	"Wicket number {N} for {O}. Somebody hold on to that ball!",
}

var hatTricks = []string{
	"Hat-trick! {O}, three in three! You will tell people you saw this one!",
	"Three in three! {O} has a hat-trick, and the place is alive!",
}

var quiets = []string{
	"Four dots in a row. Something has to give.",
	"Four dots on the trot. You can feel the squeeze.",
	"Nothing off the last four. Pressure is a bowler too.",
}

var streaks = []string{
	"{N} boundaries in a row. The bowler needs a new idea.",
	"That is {N} on the bounce! The momentum has changed ends.",
	"{N} in a row now. This is getting serious.",
}

var closeChases = []string{
	"{N} needed from {b}. Nobody is leaving now.",
	"{N} from {b}. Don't go anywhere!",
	"{N} to get, {b} to get them.",
}

var easyChases = []string{
	"{N} needed from {b}. Nearly there.",
	"Just {N} from {b} now.",
}

var steepChases = []string{
	"{N} needed from {b}. It will take something special.",
	"{N} from {b}. Stranger things have happened.",
}

var wins = []string{
	"{T} win! Worth every ball!",
	"That is it! {T} have done it!",
	"{T} win! Savour that one!",
}
