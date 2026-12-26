export type Subject = {
  mine: boolean;
  sport: string;
  stats: string;
  ghost: string;
  goals: string;
  attendance: string;
  tags?: string;
};

export const me = (sport: string, tags?: string): Subject => ({
  mine: true,
  sport,
  stats: `/me/stats/${sport}`,
  ghost: `/me/ghost/${sport}`,
  goals: "/me/goals",
  attendance: "/me/attendance",
  tags,
});

export const student = (academy: string, person: string, sport: string): Subject => ({
  mine: false,
  sport,
  stats: `${academy}/people/${person}/stats`,
  ghost: `${academy}/people/${person}/ghost`,
  goals: `${academy}/people/${person}/goals`,
  attendance: `${academy}/people/${person}/attendance`,
  tags: `${academy}/people/${person}/tags`,
});
