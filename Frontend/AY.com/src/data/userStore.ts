import { writable } from "svelte/store";
import type { User } from "../types/type";

export const userStore = writable<User | null>(null);

export function setUser(user: User) {
  userStore.set(user);
}

export function clearUser() {
  userStore.set(null);
}
