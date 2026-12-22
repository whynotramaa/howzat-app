import { TEAM_COLORS, type Mark, type Team } from "../all";
export const TODAY = new Date(2026, 11, 22);
const names = ["Aarav Menon", "Isha Rao", "Kabir Sethi", "Meera Nair", "Rohan Das", "Tara Bose", "Vihaan Iyer", "Zoya Khan", "Dev Patel", "Anaya Roy", "Arjun Shah", "Diya Kapoor", "Yash Verma", "Nila Thomas", "Omar Ali", "Riya Sen"];
export const people = names.map((name, i) => ({ id: `player-${i + 21}`, name, first: name.split(" ")[0]! }));
const t = (id: string, name: string, short: string, c: number): Team => ({ id, name, short, color: TEAM_COLORS[c]! });
export const teams = { tigers: t("tigers", "Tigers", "TIG", 1), falcons: t("falcons", "Falcons", "FAL", 0), royals: t("royals", "Royals", "ROY", 6), hawks: t("hawks-1", "Hawks", "HAW", 2), stars: t("stars", "Stars", "STA", 4), kings: t("kings-3", "Kings", "KIN", 3) };
export const over: Mark[] = [{ id: "a", k: "run", text: "1", name: "1 run" }, { id: "b", k: "four", text: "4", name: "Four" }, { id: "c", k: "dot", text: "", name: "Dot ball" }];
export const you = [0, 0, 1, 1, 5, 6, 6, 10, 11, 11, 15, 16, 22, 22, 23, 27, 28, 28, 34, 35, 35, 39, 40, 46, 47, 47, 51];
export const ghost = [0, 1, 1, 2, 2, 6, 7, 7, 8, 12, 12, 13, 13, 14, 18, 19, 19, 20, 24, 25, 25, 26, 27, 31, 31, 32, 33, 37, 38, 38];
