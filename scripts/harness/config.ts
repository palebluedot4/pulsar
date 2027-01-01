// From the template; changes belong there.
//
// The answers that the shared scripts need, from config.json, which
// `make template-update` writes. Change an answer with:
//
//   node_modules/.bin/node scripts/harness/template-update.ts --data 'commit_scopes=[api, web]'
//
// For a new language, add --data is_new=true to get its sample code too.

import { readFileSync } from "node:fs";
import { join } from "node:path";

/** What the shared scripts know about the project they are in. */
export interface Config {
  languages: readonly string[];
  /** The scopes a commit message may name; none if scopes are not used. */
  commitScopes: readonly string[];
  ci: boolean;
  postgres: boolean;
}

/** Returns the value under a key, or undefined if there is no such key. */
export function get(value: unknown, key: string): unknown {
  return typeof value === "object" && value !== null
    ? Object.getOwnPropertyDescriptor(value, key)?.value
    : undefined;
}

function strings(value: unknown, key: string): string[] {
  const list = get(value, key);
  if (!Array.isArray(list) || !list.every((item) => typeof item === "string"))
    throw new Error(`config.json: "${key}" is not a list of strings`);
  return list;
}

/** Reads config.json from the directory of the shared scripts. */
export function readConfig(directory = import.meta.dirname): Config {
  const config: unknown = JSON.parse(
    readFileSync(join(directory, "config.json"), "utf8"),
  );
  return {
    languages: strings(config, "languages"),
    commitScopes: strings(config, "commitScopes"),
    ci: get(config, "ci") === true,
    postgres: get(config, "postgres") === true,
  };
}
