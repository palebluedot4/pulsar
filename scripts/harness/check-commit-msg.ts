// From the template; changes belong there.
//
// Checks commit messages:
//
//   check-commit-msg.ts <file>                  one message; the commit-msg
//                                               hook in .githooks/ runs it
//   check-commit-msg.ts --range <base> <head> [<opener> <default>]
//                                               the commits after base, up to
//                                               head; CI runs it, and names who
//                                               opened the pull request, if it
//                                               is one, and the default branch
//
// The rules are Conventional Commits 1.0.0 (https://www.conventionalcommits.org)
// and the widths of Pro Git's commit guidelines: a header of at most 72
// characters and a body wrapped at 72. A scope must be one that config.json
// lists. No line credits an AI or a co-author: whoever commits a change answers
// for it. With --range, a fixup! commit is refused too: a rebase should have
// folded it in.
//
// Exit status: 0 if every message follows them; 1, with every problem on
// stderr, if not.

import { spawnSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { readConfig } from "./config.ts";

const types =
  "build|chore|ci|docs|feat|fix|perf|refactor|revert|style|test".split("|");
const maxWidth = 72;

// Git writes these headers itself.
const fromGit = /^(Merge |Re(vert|apply) "|(fixup|squash|amend)! )/;
const unfolded = /^(fixup|squash|amend)! /;
// A line of these kinds cannot be wrapped: a lone URL, a trailer, or an
// indented line, which quotes code or output.
const unwrappable = /^(<?https?:\/\/\S+>?$|[A-Za-z][A-Za-z-]*: \S|\s)/;
const credit =
  /^(co-authored-by|co-developed-by|assisted-by|generated-by):|^\W*generated with \[?claude/i;
// Dependabot's titles and bodies cannot be configured to follow the rules.
const bots = new Set(["dependabot[bot]"]);

/** Returns what git keeps of an edited message: no comments, no diff from -v. */
function clean(message: string): string[] {
  const [kept = ""] = message.split(/^# -+ >8 -+$/m);
  return kept
    .split(/\r?\n/)
    .filter((line) => !line.startsWith("#"))
    .join("\n")
    .trim()
    .split("\n");
}

// Counts characters as a reader does, so an emoji is one.
const segmenter = new Intl.Segmenter("en");
const width = (line: string) => Array.from(segmenter.segment(line)).length;

function scopeProblem(scope: string, allowed: readonly string[]): string[] {
  if (allowed.length === 0) return ["Scopes are not used here."];
  return allowed.includes(scope)
    ? []
    : [`"${scope}" is not a scope used here: ${allowed.join(", ")}.`];
}

/** Returns what is wrong with a message, a line each. */
export function problems(
  message: string,
  scopes: readonly string[] = [],
): string[] {
  const [header = "", separator, ...body] = clean(message);
  if (header === "") return ["The message is empty."];
  const found = body
    .filter((line) => credit.test(line))
    .map((line) => `No line credits an AI or a co-author here: ${line}`);
  if (fromGit.test(header)) return found;

  const match = /^([a-z]+)(?:\((.*?)\))?!?: (.*)$/.exec(header);
  if (match === null) {
    found.push('The header is not "<type>: <description>".');
  } else {
    const [, type = "", scope, description = ""] = match;
    if (!types.includes(type)) found.push(`"${type}" is not a known type.`);
    if (scope !== undefined) found.push(...scopeProblem(scope, scopes));
    if (/^\s/.test(description)) found.push("Two spaces follow the colon.");
    // An acronym such as HTML may come first.
    if (/^[A-Z]([^A-Z0-9]|$)/.test(description))
      found.push("The description starts with a capitalized word.");
    if (description.endsWith("."))
      found.push("The description ends with a period.");
  }
  if (width(header) > maxWidth)
    found.push(`The header has ${width(header)} characters, over ${maxWidth}.`);
  if (separator !== undefined && separator.trim() !== "")
    found.push("A blank line must follow the header.");
  for (const line of body)
    if (width(line) > maxWidth && !unwrappable.test(line))
      found.push(`A body line is over ${maxWidth} characters: ${line}`);
  return found;
}

function git(...args: string[]): string {
  const { status, stdout, stderr } = spawnSync("git", args, {
    encoding: "utf8",
  });
  if (status !== 0) throw new Error(`git ${args.join(" ")}: ${stderr}`);
  return stdout.trim();
}

function isBots(commit: string): boolean {
  return bots.has(git("log", "-1", "--format=%an", commit));
}

/**
 * Returns the messages of the commits after base, up to head, by commit. Leaves
 * out a bot's, but whoever commits chooses the author's name: in a pull request
 * it counts only if the bot opened it, which GitHub says. Leaves out what a pull
 * request brings from the default branch too: nobody can reword that.
 */
function messages(
  base: string,
  head: string,
  opener: string,
  defaultBranch: string,
): Map<string, string> {
  const skipsBots = opener === "" || bots.has(opener);
  // On a new branch GitHub gives zeros for the base, and after a forced push a
  // commit that the clone lacks. Then only the newest commit is checked. In a
  // pull request the base is a branch, which can be deleted by the time somebody
  // runs CI again. Then every commit that the default branch lacks is checked.
  const known =
    spawnSync("git", ["cat-file", "-e", `${base}^{commit}`]).status === 0;
  const range = known ? [`${base}..${head}`] : [head];
  if (!known && opener === "") range.push("--max-count=1");
  if (opener !== "" && defaultBranch !== "") range.push(`^${defaultBranch}`);
  const commits = git("rev-list", ...range)
    .split("\n")
    .filter((commit) => commit !== "")
    .filter((commit) => !skipsBots || !isBots(commit));
  return new Map(
    commits.map((commit) => [commit, git("log", "-1", "--format=%B", commit)]),
  );
}

function main(args: readonly string[]): void {
  const [mode = "", base = "", head = "", opener = "", defaultBranch = ""] =
    args;
  const checked =
    mode === "--range"
      ? messages(base, head, opener, defaultBranch)
      : new Map([["The commit message", readFileSync(mode, "utf8")]]);
  const { commitScopes } = readConfig();
  for (const [name, message] of checked) {
    const found = problems(message, commitScopes);
    if (mode === "--range" && unfolded.test(message))
      found.push("Fold it in first: git rebase --interactive --autosquash.");
    if (found.length === 0) continue;
    if (mode === "--range" && isBots(name))
      found.push(
        "A bot's commit is left out only in a pull request that the bot opened. Reword it, or squash it into one of yours.",
      );
    process.exitCode = 1;
    console.error(`${name} was refused:\n- ${found.join("\n- ")}\n`);
  }
  if (process.exitCode === 1)
    console.error(
      `Types: ${types.join(", ")}\nExample: fix: correct the contact link`,
    );
}

if (import.meta.main) main(process.argv.slice(2));
