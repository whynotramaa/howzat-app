import * as U from "../all";
const P = (id: string, name: string, handle: string, verified = false): U.Person => ({ id, name, handle, verified });
export const who: U.Person[] = [P("p-11", "Noor Haddad", "noorh"), P("p-24", "Mateo Silva", "mateo", true), P("p-37", "Ama Boateng", "ama_b", true), P("p-43", "Lena Fischer", "lenaf"), P("p-58", "Kenji Mori", "kenji"), P("p-62", "Priya Nair", "priyan"), P("p-79", "Sam Okafor", "samo"), P("p-86", "Elif Kaya", "elif")];
export const news: U.Story[] = [
  { id: "marsh-2", topic: "Environment", title: "The marsh nobody wanted just saved 1,900 homes", stand: "Engineers priced a wall for years. The answer was already there, and it costs a seventh as much.", source: "The Harbour", at: "2h ago", mins: 6, hue: 150 },
  { id: "rail-7", topic: "Transport", title: "Night trains return to the coast line after nine years", source: "Northern Post", at: "3h ago", mins: 4, hue: 260 },
  { id: "bread-4", topic: "Business", title: "Why your bakery now closes at noon", source: "Ledger", at: "4h ago", mins: 5, hue: 60 },
  { id: "moon-9", topic: "Science", title: "A second look at the crater turns up ice in the shade", source: "The Harbour", at: "5h ago", mins: 7, hue: 230 },
  { id: "film-1", topic: "Culture", title: "The projectionist who kept a cinema open alone", source: "Weekend", at: "6h ago", mins: 9, hue: 20 },
  { id: "tax-3", topic: "Politics", title: "What Thursday's vote on the harbour actually decides", source: "Ledger", at: "7h ago", mins: 3, hue: 310 },
];
export const posts: U.PostT[] = [
  { id: "1", by: who[1]!, at: "2h", text: "Up at four for this. Worth every minute of the cold. Thanks @lenaf for the push #ridgewalk", replies: 48, reposts: 212, likes: 3406 },
  { id: "2", by: who[4]!, at: "3h", text: "Eleven hours on a plane tomorrow. Settle it.", replies: 96, reposts: 14, likes: 187, liked: true },
  { id: "3", by: who[2]!, at: "5h", text: "People keep asking what a harbour engineer does all day. Mostly I count water.", replies: 23, reposts: 88, likes: 1204 },
];
export const chat: U.Msg[] = [{ id: "a", from: "p-43", name: "Lena", at: "Today, 9:12 am", text: "Are we still on for Saturday?" }, { id: "b", from: "p-43", name: "Lena", text: "I can bring the big tent if so" }, { id: "c", from: "me", text: "Yes! Leaving at six, before the traffic" }, { id: "d", from: "me", text: "Bring the tent, mine has a hole", state: "seen" }, { id: "e", from: "p-43", name: "Lena", at: "9:38 am", text: "Ha. Same hole as last year?" }];
export const txns: U.Txn[] = [{ id: "1", name: "Corner Bakery", note: "9:12 am", amount: -264, icon: U.Fork }, { id: "2", name: "Lena Fischer", note: "Campsite", amount: -1000, who: "p-43" }, { id: "3", name: "City Metro", note: "8:02 am", amount: -45, icon: U.Bus, state: "pending" }, { id: "4", name: "Harbour Works", note: "Salary", amount: 32000, icon: U.Bank }, { id: "5", name: "Green Grocer", note: "6:40 pm", amount: -898, icon: U.Cart }];
