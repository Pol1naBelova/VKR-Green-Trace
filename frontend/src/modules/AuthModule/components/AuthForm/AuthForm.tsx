import { useState } from "react";
import type { FormEvent } from "react";
import { Link } from "react-router-dom";

import { Button, Card, ErrorMessage, Input } from "../../../../ui";
import { ROUTES } from "../../../../utils/routes";
import type { AuthMode } from "../../types";
import styles from "./AuthForm.module.scss";

type AuthFormValues = {
  name: string;
  email: string;
  password: string;
};

type AuthFormProps = {
  mode: AuthMode;
  isLoading: boolean;
  error: string;
  onSubmit: (values: AuthFormValues) => Promise<void>;
};

export function AuthForm({
  mode,
  isLoading,
  error,
  onSubmit,
}: AuthFormProps) {
  const isLogin = mode === "login";

  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();

    await onSubmit({
      name,
      email,
      password,
    });
  };

  return (
    <Card className={styles.card}>
      <h1>{isLogin ? "Вход" : "Регистрация"}</h1>

      <form className={styles.form} onSubmit={handleSubmit}>
        {error && <ErrorMessage message={error} />}

        {!isLogin && (
          <Input
            label="Имя"
            value={name}
            onChange={(event) => setName(event.target.value)}
            required
          />
        )}

        <Input
          label="Email"
          type="email"
          value={email}
          onChange={(event) => setEmail(event.target.value)}
          required
        />

        <Input
          label="Пароль"
          type="password"
          value={password}
          onChange={(event) => setPassword(event.target.value)}
          required
        />

        <Button type="submit" fullWidth disabled={isLoading}>
          {isLoading
            ? isLogin
              ? "Вход..."
              : "Регистрация..."
            : isLogin
              ? "Войти"
              : "Зарегистрироваться"}
        </Button>
      </form>

      <p className={styles.footer}>
        {isLogin ? (
          <>
            Нет аккаунта?{" "}
            <Link to={ROUTES.REGISTER}>Зарегистрироваться</Link>
          </>
        ) : (
          <>
            Уже есть аккаунт? <Link to={ROUTES.LOGIN}>Войти</Link>
          </>
        )}
      </p>
    </Card>
  );
}
