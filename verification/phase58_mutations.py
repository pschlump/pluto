#!/usr/bin/env python3
"""One-at-a-time production mutations checked by Phase 58's real-Go tests."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
GAME = "game_search/game_search.go"
ROUND = "round_robin/round_robin.go"
MUTANTS = [
    ("missing-cancellation-check", GAME, "if err := s.ctx.Err(); err != nil {", "if err := error(nil); err != nil {"),
    ("depth-zero-searches-children", GAME, "if depth == 0 || s.game.Terminal() {", "if false || s.game.Terminal() {"),
    ("terminal-state-is-error", GAME, "if depth == 0 || s.game.Terminal() {", "if depth == 0 || false {"),
    ("missing-no-move-error", GAME, "return Result[M]{Nodes: 1}, ErrNoMoves", "return Result[M]{Score: 0, Nodes: 1}, nil"),
    ("missing-undo", GAME, "undoErr := s.game.Undo(move)", "undoErr := error(nil)"),
    ("score-not-negated", GAME, "score := -child.Score", "score := child.Score"),
    ("last-tie-wins", GAME, "if !best.HasMove || score > best.Score {", "if !best.HasMove || score >= best.Score {"),
    ("pruning-disabled", GAME, "if s.prune {", "if false {"),
    ("unstable-equal-priority-order", GAME, "return ordered[i].priority > ordered[j].priority", "return ordered[i].priority >= ordered[j].priority"),
    ("extra-round", ROUND, "rounds := make([]Round[T], size-1)", "rounds := make([]Round[T], size)"),
    ("rotation-not-performed", ROUND, "rotation[1] = last", "rotation[1] = rotation[1]"),
    ("bye-not-recorded", ROUND, "if a == bye {\n\t\t\t\tround.HasBye = true", "if a == bye {\n\t\t\t\tround.HasBye = false"),
    ("wrong-original-index", ROUND, "AIndex: a, BIndex: b,", "AIndex: b, BIndex: a,"),
]


def main():
    env = os.environ.copy()
    for name, rel, old, _ in MUTANTS:
        count = (ROOT / rel).read_text().count(old)
        if count != 1:
            raise RuntimeError(f"{name}: replacement count is {count}, want 1 in {rel}")
    survivors = []
    for name, rel, old, new in MUTANTS:
        with tempfile.TemporaryDirectory(prefix="pluto-p58-mutant-") as tmp:
            shutil.copytree(ROOT, tmp, dirs_exist_ok=True, copy_function=shutil.copyfile, ignore=shutil.ignore_patterns(".git", "assets"))
            path = Path(tmp) / rel
            source = path.read_text()
            if source.count(old) != 1:
                raise RuntimeError(f"{name}: replacement count is {source.count(old)}, want 1 in {rel}")
            path.write_text(source.replace(old, new, 1))
            package = "./game_search" if rel == GAME else "./round_robin"
            try:
                production = subprocess.run(["go", "test", "-race", package], cwd=tmp, env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (production test timeout)", flush=True)
                continue
            if production.returncode != 0:
                print(f"KILL {name} (production tests)", flush=True)
                continue
            try:
                differential = subprocess.run(["go", "test", "-race", "-run", "Phase58", "-count=1", "."], cwd=Path(tmp) / "verification", env=env, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=180)
            except subprocess.TimeoutExpired:
                print(f"KILL {name} (Phase 58 test timeout)", flush=True)
                continue
            if differential.returncode != 0:
                print(f"KILL {name} (Phase 58 differential/regression tests)", flush=True)
            else:
                survivors.append(name)
                print(f"SURVIVOR {name}", flush=True)
    print(f"Phase 58 mutation result: {len(MUTANTS)-len(survivors)}/{len(MUTANTS)} killed")
    if survivors:
        print("Survivors: " + ", ".join(survivors))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
