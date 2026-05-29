import { NavLink } from "react-router-dom";

import { useAuth } from "../../contexts/AuthContext/AuthContext";
import { ROUTES } from "../../utils/routes";
import { Button } from "../../ui";
import styles from "./Header.module.scss";

export function Header() {
  const { isAuth, user, logout } = useAuth();

  return (
    <header className={styles.header}>
      <NavLink to={ROUTES.HOME} className={styles.logo}>
        <span className={styles.logoIcon}>
          <svg
            width="28"
            height="28"
            viewBox="0 0 32 32"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <path
              d="M26.8 4.8C17.2 5.1 9.8 10.4 8.2 18.5C7.6 21.7 8.5 24.4 10.4 26.1C12.4 27.8 15.4 28.2 18.4 27.1C25.9 24.3 29.3 15.5 26.8 4.8Z"
              fill="currentColor"
            />
            <path
              d="M5.5 27.2C9.7 19.1 15.4 13.5 23.2 9.3"
              stroke="white"
              strokeWidth="2.2"
              strokeLinecap="round"
            />
            <path
              d="M8.3 12.2C6.1 8.2 3.5 6.1 1.7 5.2C1.1 10.3 2.2 14.1 4.9 16.2C6.1 17.2 7.4 17.6 8.8 17.5"
              fill="currentColor"
              opacity="0.65"
            />
          </svg>
        </span>

        <span>Зеленый след</span>
      </NavLink>

      <nav className={styles.nav}>
        <NavLink to={ROUTES.MAP}>Карта</NavLink>
        <NavLink to={ROUTES.BRANDS}>Эко-бренды</NavLink>
        <NavLink to={ROUTES.ARTICLES}>Статьи</NavLink>
        <NavLink to={ROUTES.EVENTS}>События</NavLink>
        {isAuth && <NavLink to={ROUTES.STATS}>Статистика</NavLink>}

        {isAuth && user ? (
          <div className={styles.userBlock}>
            {(user.role === "moderator" || user.role === "admin") && (
              <NavLink to={ROUTES.MODERATOR}>Модерация</NavLink>
            )}

            <NavLink to={ROUTES.PROFILE} className={styles.userName}>
              {user.name || user.email}
            </NavLink>

            <Button variant="ghost" onClick={logout}>
              Выйти
            </Button>
          </div>
        ) : (
          <NavLink to={ROUTES.LOGIN} className={styles.loginButton}>
            Войти
          </NavLink>
        )}
      </nav>
    </header>
  );
}
