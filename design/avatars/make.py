import sys
from multiprocessing import Pool
from pathlib import Path

from face import Portrait
from players import PLAYERS


def save(target, spec):
    seed = sum(ord(c) * (i + 3) for i, c in enumerate(spec["name"]))
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(Portrait(seed, spec).draw())


def main():
    out = Path(sys.argv[1])
    jobs = []
    for sport, roles in PLAYERS.items():
        for role, people in roles.items():
            for index, spec in enumerate(people, 1):
                jobs.append((out / sport / f"{role}-{index:02}.svg", spec))
    with Pool() as pool:
        pool.starmap(save, jobs)


if __name__ == "__main__":
    main()
