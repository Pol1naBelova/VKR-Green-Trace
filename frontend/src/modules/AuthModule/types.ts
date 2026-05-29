import type { User } from "../../types/user";

export type LoginRequest = {
  email: string;
  password: string;
};

export type RegisterRequest = {
  email: string;
  password: string;
  name: string;
};

export type AuthResponse = {
  token: string;
  user: User;
};

export type AuthMode = "login" | "register";