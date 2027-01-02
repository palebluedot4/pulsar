// From the template; changes belong there.
//
// Takes the template's changes. The maintainer runs `make template-update`, on a
// branch with a clean working tree: it needs the network, and writes files that
// the sandbox protects. Arguments go to `copier update`, as --data 'ci=false'.
//
// Copier exits 0 on a conflict, and says nothing when it deletes or renames a
// file that this project has edited, so this script looks for both. Nor does it
// touch the files that are the project's own: this script adds those that a new
// answer or version needs, and shows what changed in the others.
//
// Exit status: 0 if the update is clean and `make check` passes; 3 on a
// conflict; 4 if an edit of this project was dropped; 5 if the check fails;
// otherwise that of the command that failed, such as Copier's own.

import { spawnSync } from "node:child_process";
import {
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";

const copier = "copier@9.19.3";
const answersFile = ".copier-answers.yml";
// Code that the template gives a new project to start from, as in copier.yml.
const sample = /^(main\.go$|(internal|src|tests|infra)\/)/;

class CommandError extends Error {
  readonly status: number;

  constructor(command: string, status: number | null) {
    super(`${command} failed.`);
    this.status = status ?? 1;
  }
}

/** Runs a program in sight of the user, and throws unless it succeeds. */
function run(command: string, ...args: readonly string[]): void {
  const { status, error } = spawnSync(command, args, { stdio: "inherit" });
  if (error) throw error;
  if (status !== 0) throw new CommandError(command, status);
}

/** Returns what git prints. */
function git(...args: readonly string[]): Buffer {
  const { status, stdout, error } = spawnSync("git", args, {
    stdio: ["ignore", "pipe", "inherit"],
    maxBuffer: Infinity,
  });
  if (error) throw error;
  // git grep exits 1 when it finds nothing.
  if (status !== 0 && !(args[0] === "grep" && status === 1))
    throw new CommandError("git", status);
  return stdout;
}

/** Returns the names that git prints under -z, which quotes none of them. */
function names(...args: readonly string[]): string[] {
  return git(...args)
    .toString()
    .split("\0")
    .filter((name) => name !== "");
}

/** Returns each file with a conflict: unmerged, marked by Copier, or rejected. */
function conflicts(): string[] {
  const marker = "^(<{7} before updating|>{7} after updating)$";
  return [
    ...names("diff", "--name-only", "-z", "--diff-filter=U"),
    ...names("grep", "--untracked", "-lzE", marker),
    ...names("ls-files", "--others", "-z", "--", "*.rej"),
  ];
}

/**
 * Returns each file that this project had edited and that the update deleted
 * or, if it is binary, replaced. Old is the project as the old template made it.
 */
function droppedEdits(old: string): string[] {
  const deleted = names("diff", "--name-only", "-z", "--diff-filter=D");
  const binary = names("diff", "--numstat", "-z")
    .filter((line) => line.startsWith("-\t-\t"))
    .map((line) => line.slice("-\t-\t".length));
  return [...new Set([...deleted, ...binary])].filter((file) => {
    const made = join(old, file);
    return (
      !existsSync(made) ||
      !git("show", `HEAD:${file}`).equals(readFileSync(made))
    );
  });
}

/** Returns the answers without what Copier itself keeps with them. */
function withoutSettings(answers: string): string {
  return answers.replaceAll(/^_.*\n/gm, "");
}

/** Makes a project from some answers and the version that this one is at now. */
function render(answers: string, directory: string): void {
  const now = readFileSync(answersFile, "utf8");
  const setting = (key: string) => {
    const value = new RegExp(`^${key}: (.+)$`, "m").exec(now)?.[1];
    if (value === undefined) throw new Error(`${answersFile} has no ${key}.`);
    // YAML quotes a commit of digits alone.
    return value.replace(/^'(.*)'$/, "$1");
  };
  const data = `${directory}.yml`;
  writeFileSync(data, withoutSettings(answers));
  run(
    "uvx",
    copier,
    "copy",
    "--quiet",
    "--defaults",
    `--vcs-ref=${setting("_commit")}`,
    `--data-file=${data}`,
    setting("_src_path"),
    directory,
  );
}

/** Returns the files under a directory, by path from it. */
function files(directory: string): string[] {
  return readdirSync(directory, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile())
    .map((entry) =>
      join(entry.parentPath, entry.name).slice(directory.length + 1),
    );
}

/**
 * Adds each file that the template makes now but did not before, unless this
 * project has it. Same is the new version with the old answers, and with sample
 * code if there is some now, in the package of now: that in there comes from no
 * new answer, and the project has its own by now.
 */
function addFiles(old: string, same: string, now: string): void {
  for (const file of files(now)) {
    if (existsSync(join(old, file)) || existsSync(file)) continue;
    if (sample.test(file) && existsSync(join(same, file))) continue;
    mkdirSync(dirname(file), { recursive: true });
    copyFileSync(join(now, file), file);
    console.log(`Added ${file}`);
  }
}

/** Shows what the template changed in files that the update left as they were. */
function showChanges(old: string, now: string): void {
  const updated = new Set(names("diff", "--name-only", "-z", "HEAD"));
  for (const file of files(old)) {
    if (updated.has(file) || sample.test(file) || !existsSync(file)) continue;
    const [before, after] = [join(old, file), join(now, file)];
    if (!existsSync(after)) {
      console.log(`${file} is this project's own; the template dropped it.`);
    } else if (!readFileSync(before).equals(readFileSync(after))) {
      console.log(`${file} is this project's own. Take what it needs of this:`);
      // It exits 1, since the files differ.
      spawnSync(
        "git",
        ["--no-pager", "diff", "--no-index", "--", before, after],
        { stdio: "inherit" },
      );
    }
  }
}

function update(scratch: string, args: readonly string[]): number {
  const old = join(scratch, "old");
  const now = join(scratch, "now");
  const answers = readFileSync(answersFile, "utf8");

  render(answers, old);
  run("uvx", copier, "update", "--defaults", ...args);

  const conflicting = conflicts();
  if (conflicting.length > 0)
    console.error(
      `Conflicts to resolve:\n${[...new Set(conflicting)].toSorted().join("\n")}`,
    );
  const dropped = droppedEdits(old);
  if (dropped.length > 0)
    console.error(
      `Edits of this project were dropped; see git show HEAD:<file>:\n${dropped.join("\n")}`,
    );

  const answersNow = readFileSync(answersFile, "utf8");
  render(answersNow, now);
  let before = answers;
  for (const key of ["is_new", "package_name"]) {
    const line = new RegExp(`^${key}: .*$`, "m");
    before = before.replace(line, (own) => line.exec(answersNow)?.[0] ?? own);
  }
  let same = now;
  if (withoutSettings(before) !== withoutSettings(answersNow)) {
    const directory = join(scratch, "same");
    try {
      render(before, directory);
      same = directory;
    } catch (error) {
      if (!(error instanceof CommandError)) throw error;
      console.error(
        "This version refuses an old answer, so no sample is added.",
      );
    }
  }
  addFiles(old, same, now);
  showChanges(old, now);
  if (conflicting.length > 0) return 3;
  if (dropped.length > 0) return 4;

  // A question that is new since the last update took its default.
  run("git", "--no-pager", "diff", "--", answersFile);
  if (spawnSync("make", ["setup", "check"], { stdio: "inherit" }).status !== 0)
    return 5;
  console.log(`Review the diff, then commit it with ${answersFile}.`);
  return 0;
}

const scratch = mkdtempSync(join(tmpdir(), "template-update-"));
try {
  process.exitCode = update(scratch, process.argv.slice(2));
} catch (error) {
  console.error(error instanceof Error ? error.message : error);
  process.exitCode = error instanceof CommandError ? error.status : 1;
} finally {
  rmSync(scratch, { recursive: true, force: true });
}
