package engine

type CricketRules struct {
	Overs             int  `json:"overs"`
	BallsPerOver      int  `json:"balls_per_over"`
	Players           int  `json:"players"`
	MaxOversPerBowler int  `json:"max_overs_per_bowler"`
	WideRuns          int  `json:"wide_runs"`
	NoBallRuns        int  `json:"no_ball_runs"`
	FreeHit           bool `json:"free_hit"`
	Declarations      bool `json:"declarations"`
	MaxSubs           int  `json:"max_subs"`
}

func CricketDefaults() CricketRules {
	return CricketRules{Overs: 20, BallsPerOver: 6, Players: 11, WideRuns: 1, NoBallRuns: 1, FreeHit: true, MaxSubs: 1}
}

type CricketState struct {
	Rules    CricketRules     `json:"rules"`
	Knockout bool             `json:"knockout"`
	Lineups  Lineups          `json:"lineups"`
	Toss     *CricketToss     `json:"toss"`
	Innings  []CricketInnings `json:"innings"`
	Carry    [2]int           `json:"carry"`
	Subs     []CricketSub     `json:"subs"`
}

type CricketSub struct {
	Team    int    `json:"team"`
	Off     string `json:"off"`
	On      string `json:"on"`
	Injury  bool   `json:"injury"`
	Innings int    `json:"innings"`
	Over    string `json:"over"`
}

type CricketToss struct {
	Winner   string `json:"winner"`
	Decision string `json:"decision"`
}

type CricketExtras struct {
	Wides   int `json:"wides"`
	NoBalls int `json:"no_balls"`
	Byes    int `json:"byes"`
	LegByes int `json:"leg_byes"`
	Penalty int `json:"penalty"`
}

type CricketBatter struct {
	ID       string  `json:"id"`
	Runs     int     `json:"runs"`
	Balls    int     `json:"balls"`
	Dots     int     `json:"dots"`
	Fours    int     `json:"fours"`
	Sixes    int     `json:"sixes"`
	Out      bool    `json:"out"`
	Hurt     bool    `json:"hurt"`
	HowOut   string  `json:"how_out"`
	Bowler   string  `json:"bowler"`
	Fielder  string  `json:"fielder"`
	Progress []Point `json:"progress"`
	Scored   [7]int  `json:"scored"`
	Stages   Stages  `json:"stages"`
	Lives    int     `json:"lives"`
	LifeRuns int     `json:"life_runs"`
}

type Stages [3]CricketStage

type CricketStage struct {
	Runs    int `json:"runs"`
	Balls   int `json:"balls"`
	Wickets int `json:"wickets"`
}

type CricketBowler struct {
	ID      string `json:"id"`
	Balls   int    `json:"balls"`
	Runs    int    `json:"runs"`
	Wickets int    `json:"wickets"`
	Maidens int    `json:"maidens"`
	Dots    int    `json:"dots"`
	Wides   int    `json:"wides"`
	NoBalls int    `json:"no_balls"`
	Gave    [7]int `json:"gave"`
	Stages  Stages `json:"stages"`
	Missed  int    `json:"missed"`
}

type CricketFielder struct {
	ID        string `json:"id"`
	Catches   int    `json:"catches"`
	RunOuts   int    `json:"run_outs"`
	Stumpings int    `json:"stumpings"`

	Dropped         int `json:"dropped"`
	MissedRunOuts   int `json:"missed_run_outs"`
	MissedStumpings int `json:"missed_stumpings"`
	Misfields       int `json:"misfields"`
}

type CricketMark struct {
	EventID string `json:"event_id"`
	Text    string `json:"text"`
	Kind    string `json:"kind"`
	Legal   bool   `json:"legal"`
}

type CricketFall struct {
	Batter string `json:"batter"`
	Wicket int    `json:"wicket"`
	Runs   int    `json:"runs"`
	Over   string `json:"over"`
}

type CricketPartnership struct {
	Batters [2]string `json:"batters"`
	Runs    int       `json:"runs"`
	Balls   int       `json:"balls"`
}

type CricketShot struct {
	Batter string `json:"batter"`
	Bowler string `json:"bowler"`
	Zone   int    `json:"zone"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Runs   int    `json:"runs"`
}

type CricketPitch struct {
	Batter string `json:"batter"`
	Bowler string `json:"bowler"`
	Length int    `json:"length"`
	Line   int    `json:"line"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Runs   int    `json:"runs"`
	Wicket bool   `json:"wicket"`
}

type CricketInnings struct {
	Batting      int                  `json:"batting"`
	SuperOver    bool                 `json:"super_over"`
	Overs        int                  `json:"overs"`
	Target       int                  `json:"target"`
	Runs         int                  `json:"runs"`
	Wickets      int                  `json:"wickets"`
	Balls        int                  `json:"balls"`
	Extras       CricketExtras        `json:"extras"`
	Striker      string               `json:"striker"`
	NonStriker   string               `json:"non_striker"`
	Bowler       string               `json:"bowler"`
	PrevBowler   string               `json:"prev_bowler"`
	FreeHit      bool                 `json:"free_hit"`
	Batters      []CricketBatter      `json:"batters"`
	Bowlers      []CricketBowler      `json:"bowlers"`
	Fielders     []CricketFielder     `json:"fielders"`
	ThisOver     []CricketMark        `json:"this_over"`
	OverRuns     int                  `json:"over_runs"`
	OverSplit    bool                 `json:"over_split"`
	Falls        []CricketFall        `json:"falls"`
	Partnerships []CricketPartnership `json:"partnerships"`
	Shots        []CricketShot        `json:"shots"`
	Pitches      []CricketPitch       `json:"pitches"`
	Closed       bool                 `json:"closed"`
	Reason       string               `json:"reason"`
}

type CricketWicket struct {
	Kind    string `json:"kind"`
	Batter  string `json:"batter"`
	Fielder string `json:"fielder,omitempty"`
}

type CricketBall struct {
	Striker    string         `json:"striker"`
	NonStriker string         `json:"non_striker"`
	Bowler     string         `json:"bowler"`
	BatRuns    int            `json:"bat_runs"`
	Wide       bool           `json:"wide,omitempty"`
	NoBall     bool           `json:"no_ball,omitempty"`
	Byes       int            `json:"byes,omitempty"`
	LegByes    int            `json:"leg_byes,omitempty"`
	Boundary   bool           `json:"boundary,omitempty"`
	Wicket     *CricketWicket `json:"wicket,omitempty"`
	Zone       int            `json:"zone,omitempty"`
	Length     int            `json:"length,omitempty"`
	Line       int            `json:"line,omitempty"`
	SpotX      int            `json:"spot_x,omitempty"`
	SpotY      int            `json:"spot_y,omitempty"`
	ReachX     int            `json:"reach_x,omitempty"`
	ReachY     int            `json:"reach_y,omitempty"`
	SwapStrike *bool          `json:"swap_strike,omitempty"`
}

type CricketOpen struct {
	Batting    string `json:"batting"`
	Striker    string `json:"striker"`
	NonStriker string `json:"non_striker"`
	Bowler     string `json:"bowler"`
}

type CricketBowlerChange struct {
	Bowler string `json:"bowler"`
	Injury bool   `json:"injury,omitempty"`
}

type CricketRetire struct {
	Batter string `json:"batter"`
	Hurt   bool   `json:"hurt"`
}

type CricketBatterIn struct {
	Batter   string `json:"batter"`
	TimedOut bool   `json:"timed_out,omitempty"`
}

type CricketSwap struct {
	Team   string `json:"team"`
	Off    string `json:"off"`
	On     string `json:"on"`
	Injury bool   `json:"injury,omitempty"`
}

type CricketPenalty struct {
	Team string `json:"team"`
	Runs int    `json:"runs"`
}

type CricketMiss struct {
	Kind    string `json:"kind"`
	Batter  string `json:"batter"`
	Bowler  string `json:"bowler"`
	Fielder string `json:"fielder,omitempty"`
}

type CricketTarget struct {
	Target int `json:"target"`
	Overs  int `json:"overs"`
}

type CricketInningsEnd struct {
	Reason string `json:"reason"`
}
