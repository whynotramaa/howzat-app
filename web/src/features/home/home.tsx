import { usePlace } from "../../app/session";
import { PlayerHome } from "./player";
import { Today } from "./today";

export function Home() {
  const { side } = usePlace();
  return side === "player" ? <PlayerHome /> : <Today />;
}
