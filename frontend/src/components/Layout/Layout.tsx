import { Outlet } from "react-router-dom";
import styles from "./Layout.module.scss";
import { Header } from "../Header/Header";

export function Layout() {
  return (
    <div className={styles.layout}>
      <Header />
      <main className={styles.main}>
        <Outlet />
      </main>
    </div>
  );
}