import { api, type Admin } from "./api";

export const session = $state<{ admin: Admin | null; loaded: boolean }>({
  admin: null,
  loaded: false,
});

export async function refresh(): Promise<void> {
  try {
    session.admin = await api.me();
  } catch {
    session.admin = null;
  }
  session.loaded = true;
}
