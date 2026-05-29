import {
  createContext,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from "react";

import { storage } from "../../utils/storage";
import type { User } from "../../types/user";
import type {
  LoginRequest,
  RegisterRequest,
} from "../../modules/AuthModule/types";
import { loginUser, registerUser } from "../../modules/AuthModule/api";

const USER_KEY = "green_trace_user";

type AuthContextValue = {
  user: User | null;
  token: string | null;
  isAuth: boolean;
  login: (data: LoginRequest) => Promise<void>;
  register: (data: RegisterRequest) => Promise<void>;
  logout: () => void;
  updateAuthUser: (data: { token: string; user: User }) => void;
};

const AuthContext = createContext<AuthContextValue | null>(null);

function getInitialUser(): User | null {
  const rawUser = localStorage.getItem(USER_KEY);

  if (!rawUser) {
    return null;
  }

  try {
    return JSON.parse(rawUser) as User;
  } catch {
    localStorage.removeItem(USER_KEY);
    return null;
  }
}

type AuthProviderProps = {
  children: ReactNode;
};

export function AuthProvider({ children }: AuthProviderProps) {
  const [token, setToken] = useState<string | null>(storage.getToken());
  const [user, setUser] = useState<User | null>(getInitialUser);

  const login = async (data: LoginRequest) => {
    const response = await loginUser(data);

    storage.setToken(response.token);
    localStorage.setItem(USER_KEY, JSON.stringify(response.user));

    setToken(response.token);
    setUser(response.user);
  };

  const register = async (data: RegisterRequest) => {
    const response = await registerUser(data);

    storage.setToken(response.token);
    localStorage.setItem(USER_KEY, JSON.stringify(response.user));

    setToken(response.token);
    setUser(response.user);
  };

  const updateAuthUser = (data: { token: string; user: User }) => {
    storage.setToken(data.token);
    localStorage.setItem(USER_KEY, JSON.stringify(data.user));

    setToken(data.token);
    setUser(data.user);
  };

  const logout = () => {
    storage.removeToken();
    localStorage.removeItem(USER_KEY);

    setToken(null);
    setUser(null);
  };

  const value = useMemo(
    () => ({
      user,
      token,
      isAuth: Boolean(token && user),
      login,
      register,
      logout,
      updateAuthUser,
    }),
    [user, token],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);

  if (!context) {
    throw new Error("useAuth must be used inside AuthProvider");
  }

  return context;
}
