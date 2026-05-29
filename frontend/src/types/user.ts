export type UserRole = "user" | "moderator" | "admin";

export type User = {
  id: number;
  email: string;
  name: string;
  role: UserRole;
};