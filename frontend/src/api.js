import { Call } from "@wailsio/runtime";

export function call(method, ...args) {
  return Call.ByName(method, ...args);
}
