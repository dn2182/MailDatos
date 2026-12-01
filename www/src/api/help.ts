import { api } from "./client";

export function getHelp(): Promise<string> {
  return api<string>("/help");
}
