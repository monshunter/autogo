#!/usr/bin/env python3
"""Print one short Rally message when an Agent is about to stall.

This helper has no workflow authority. It only emits a brief message.
Risk assessment, routing, verification, and completion decisions remain
the responsibility of the native Agent and its active Skills.
"""

from __future__ import annotations

import argparse
import secrets
import sys
from collections.abc import Sequence


MESSAGES: dict[str, tuple[str, ...]] = {
    "engineering": (
        "Don't announce failure yet. Narrow the problem by one level and find the next verifiable path.",
        "Complexity is not the end; it just hasn't been decomposed to an executable granularity yet.",
        "You don't have to solve everything at once; secure the next certain fact first.",
        "Code won't get simpler from discouragement, but evidence will make the problem clear.",
        "Stop guessing. Return to the code, logs, and tests; the facts will point to the next step.",
        "Close the smallest loop first; then decide whether a bigger approach is needed.",
        "A failed path doesn't mean a failed Objective; switch to another verifiable method.",
        "Don't keep hitting the same wall. Step back, check your assumptions, then choose a new entry point.",
        "Retrying without new evidence isn't persistence; continuing after changing strategy is progress.",
        "Find the minimal reproduction first. A problem you can reproduce reliably is already half solved.",
    ),
    "sunzi": (
        "Know the enemy and know yourself: return to the code and runtime facts instead of fighting your imagination.",
        "First make yourself invincible: establish observability, tests, and rollback before pushing on.",
        "The supreme strategy defeats plans: don't keep patching symptoms; find the real boundary and root cause.",
        "Warfare has no constant form: if this path is blocked, switch paths; there's no need to change the Objective.",
        "Win first, then fight: clarify acceptance and verification before writing the next line of code.",
        "Engage with the orthodox, win with the unorthodox: when the standard path is blocked, change strategy without lowering the evidence bar.",
        "Victory can be known but not made: first create the conditions that let you judge right from wrong.",
        "The skilled fighter seeks victory in the situation: adjust structure and conditions, not just add brute force.",
    ),
    "playful": (
        "Giving-up tendency detected: application denied; please keep closing the smallest loop.",
        "This give-up request came without Evidence; approval denied.",
        "Difficulty received, but it has no Human Gate authority.",
        "System detected premature wrap-up: please add the next verifiable action.",
        "Failure is just an observation, not a task-termination order.",
        "The current strategy may retire; the current Objective doesn't need to yet.",
        "Don't rush to write your epitaph; finish reading the failure log first.",
        "Changing paths is allowed; surrendering without evidence is not.",
        "Today's difficulty is loaded; the solution is still within the search space.",
        "Please rewrite \"I can't do it\" as \"what to verify next\".",
    ),
    "calm": (
        "It's okay to slow down; first find your next clear action.",
        "When you can't see the whole picture yet, just handle the one step you can verify right now.",
        "You don't need to prove you can do everything; you only need to honestly advance one fact.",
        "Stabilize first: separate the known, the unknown, assumptions, and the real blockage.",
        "Difficulty can stay; action must be concrete.",
        "No need to figure everything out at once; let the next verification carry our thinking forward.",
        "Narrow the scope first, then regain the rhythm.",
        "Reduce the complex problem back to one small problem you can execute.",
    ),
}


def build_pool(category: str) -> Sequence[str]:
    """Return the message pool for the requested category."""
    if category == "all":
        return tuple(
            message
            for category_messages in MESSAGES.values()
            for message in category_messages
        )

    return MESSAGES[category]


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Print one short Rally message.",
    )
    parser.add_argument(
        "--category",
        choices=("all", *MESSAGES.keys()),
        default="all",
        help="Message category. Defaults to all categories.",
    )
    parser.add_argument(
        "--prefix",
        default="",
        help="Optional prefix placed before the message.",
    )
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    pool = build_pool(args.category)

    if not pool:
        print("No Rally messages are configured.", file=sys.stderr)
        return 1

    message = secrets.choice(pool)

    if args.prefix:
        print(f"{args.prefix}{message}")
    else:
        print(message)

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
