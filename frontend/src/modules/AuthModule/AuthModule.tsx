import { useState } from "react";
import { useNavigate } from "react-router-dom";

import { useAuth } from "../../contexts/AuthContext/AuthContext";
import { ROUTES } from "../../utils/routes";
import type { AuthMode } from "./types";
import { AuthForm } from "./components/AuthForm/AuthForm";
import styles from "./AuthModule.module.scss";

type AuthModuleProps = {
  mode: AuthMode;
};

export function AuthModule({ mode }: AuthModuleProps) {
  const navigate = useNavigate();
  const { login, register } = useAuth();

  const [error, setError] = useState("");
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (values: {
    name: string;
    email: string;
    password: string;
  }) => {
    setError("");
    setIsLoading(true);

    try {
      if (mode === "login") {
        await login({
          email: values.email,
          password: values.password,
        });
      } else {
        await register({
          name: values.name,
          email: values.email,
          password: values.password,
        });
      }

      navigate(ROUTES.MAP);
    } catch {
      setError(
        mode === "login"
          ? "Не удалось войти. Проверьте email и пароль."
          : "Не удалось зарегистрироваться. Возможно, email уже занят."
      );
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className={styles.module}>
      <AuthForm
        mode={mode}
        error={error}
        isLoading={isLoading}
        onSubmit={handleSubmit}
      />
    </div>
  );
}