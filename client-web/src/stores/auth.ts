import { create } from "zustand";
import { persist } from "zustand/middleware";
import { getApiError } from "../services/api";
import type { LoginItem, SignupItem } from "../services/auth";
import authService from "../services/auth";

const authStoreKey = "auth-storage";

interface CurrentUser {
  username: string;
  displayName: string;
}

interface AuthActions {
  signup: (input: SignupItem) => Promise<void>;
  login: (input: LoginItem) => Promise<void>;
  logout: () => Promise<void>;
  logoutAll: () => Promise<void>;
  verifySession: () => Promise<void>;
  clearSession: () => void;
  updateUsername: (newUsername: string) => void;
  updateDisplayName: (newDisplayName: string) => void;
}

interface AuthState {
  user: CurrentUser | null;
  isLoading: boolean;
  actions: AuthActions;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      isLoading: false,

      actions: {
        clearSession: () => {
          set(() => ({
            user: null,
            isLoading: false,
          }));
          localStorage.removeItem(authStoreKey);
        },

        signup: async (input) => {
          if (get().user || get().isLoading) return;

          set(() => ({ isLoading: true }));

          try {
            await authService.signup({ ...input });
          } catch (err: unknown) {
            throw getApiError(err);
          } finally {
            set(() => ({ isLoading: false }));
          }
        },

        login: async (input) => {
          if (get().user || get().isLoading) return;

          set(() => ({ isLoading: true }));

          try {
            const data = await authService.login({ ...input });

            set(() => ({
              user: {
                username: data.username,
                displayName: data.displayName,
              },
            }));
          } catch (err: unknown) {
            throw getApiError(err);
          } finally {
            set(() => ({ isLoading: false }));
          }
        },

        logout: async () => {
          if (!get().user || get().isLoading) return;

          set(() => ({ isLoading: true }));

          try {
            await authService.logout();
          } finally {
            get().actions.clearSession();
          }
        },

        logoutAll: async () => {
          if (!get().user || get().isLoading) return;

          set(() => ({ isLoading: true }));

          try {
            await authService.logoutAll();
            get().actions.clearSession();
          } catch (err: unknown) {
            throw getApiError(err);
          }
        },

        verifySession: async () => {
          try {
            const user = await authService.session();
            set(() => ({
              user: {
                username: user.username,
                displayName: user.displayName,
              },
              isLoading: false,
            }));
          } catch {
            get().actions.clearSession();
          }
        },

        updateUsername: (newUsername: string) => {
          set((state: AuthState) => {
            if (!state.user) return {};

            return {
              user: {
                ...state.user,
                username: newUsername,
              },
            };
          });
        },

        updateDisplayName: (newDisplayName: string) => {
          set((state: AuthState) => {
            if (!state.user) return {};

            return {
              user: {
                ...state.user,
                displayName: newDisplayName,
              },
            };
          });
        },
      },
    }),
    {
      name: authStoreKey,
      partialize: (state) => ({
        user: state.user,
      }),
    },
  ),
);

export const useUser = () => useAuthStore((state) => state.user);
export const useLoading = () => useAuthStore((state) => state.isLoading);
export const useSignup = () => useAuthStore((state) => state.actions.signup);
export const useLogin = () => useAuthStore((state) => state.actions.login);
export const useLogout = () => useAuthStore((state) => state.actions.logout);
export const useLogoutAll = () => useAuthStore((state) => state.actions.logoutAll);
export const useUpdateUsernameInStore = () => useAuthStore((state) => state.actions.updateUsername);
export const useUpdateDisplayNameInStore = () =>
  useAuthStore((state) => state.actions.updateDisplayName);
