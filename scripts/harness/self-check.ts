// From the template; changes belong there.
//
// Checks that the shared harness is wired up in this project: that the hooks
// refuse what they should, that no conflict marker of a template update was
// left behind, and that AGENTS.md and docs/harness.md name files that exist.
// The scripts' own tests are in the template.
//
// Exit status: 0 if all of it holds; 1, with each problem on stderr, if not.

import { spawnSync } from "node:child_process";
import {
  existsSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";

const root = process.cwd();

function run(command: string, args: readonly string[], input = "") {
  return spawnSync(command, args, {
    cwd: root,
    encoding: "utf8",
    input,
    env: { ...process.env, CLAUDE_PROJECT_DIR: root },
  });
}

/** Returns a problem if the format hook lets unreadable input pass. */
function formatHook(): string[] {
  const { status } = run(process.execPath, [".claude/hooks/format.ts"], "{");
  return status === 2
    ? []
    : [`The format hook exits ${status}, not 2, on unreadable input.`];
}

/** Returns a problem for each message that the commit hook judges wrongly. */
function commitHook(): string[] {
  const directory = mkdtempSync(join(tmpdir(), "self-check-"));
  const status = (message: string) => {
    const file = join(directory, "message");
    writeFileSync(file, message);
    return run(".githooks/commit-msg", [file]).status;
  };
  try {
    return [
      ...(status("No type\n") === 1
        ? []
        : ["The commit hook accepts a message without a type."]),
      ...(status("fix: correct a link\n") === 0
        ? []
        : ["The commit hook refuses a correct message."]),
    ];
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
}

/** Returns each line that Copier wrote to mark a conflict. */
function conflictMarkers(): string[] {
  const pattern = "^(<{7} before updating|>{7} after updating)$";
  const { stdout } = run("git", ["grep", "--untracked", "-nE", pattern]);
  return stdout
    .split("\n")
    .filter((line) => line !== "")
    .map((line) => `A conflict is not resolved: ${line}`);
}

/**
 * Returns each path that a file names and that does not exist. A path in code
 * counts only if its first directory exists, so `owner/repository` does not,
 * and only if git does not ignore it, so `dist/` may be missing.
 */
function missingPaths(file: string): string[] {
  if (!existsSync(join(root, file))) return [];
  const content = readFileSync(join(root, file), "utf8");
  const code = [...content.matchAll(/`([\w.@-]+\/[\w./@-]*)`/g)]
    .map(([, path = ""]) => path)
    .filter((path) => existsSync(join(root, path.split("/")[0] ?? "")));
  // A link inside code is an example of one.
  const prose = content.replaceAll(/(`+)[^]*?\1/g, "");
  const links = [...prose.matchAll(/\]\((?!\w+:|#)([^)#\s]+)[^)]*\)/g)].map(
    ([, path = ""]) => join(dirname(file), path),
  );
  return [...new Set([...code, ...links])]
    .filter((path) => !existsSync(join(root, path)))
    .filter((path) => run("git", ["check-ignore", "-q", path]).status !== 0)
    .map((path) => `${file} names ${path}, which does not exist.`);
}

const problems = [
  ...formatHook(),
  ...commitHook(),
  ...conflictMarkers(),
  ...missingPaths("AGENTS.md"),
  ...missingPaths("docs/harness.md"),
];
if (problems.length > 0) {
  console.error(problems.join("\n"));
  process.exitCode = 1;
}
