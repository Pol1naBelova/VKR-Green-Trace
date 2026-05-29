import type { TextareaHTMLAttributes } from "react";
import styles from "./Textarea.module.scss";

type TextareaProps = TextareaHTMLAttributes<HTMLTextAreaElement> & {
  label?: string;
  error?: string;
};

export function Textarea({
  label,
  error,
  className = "",
  ...props
}: TextareaProps) {
  return (
    <label className={styles.wrapper}>
      {label && <span className={styles.label}>{label}</span>}

      <textarea className={[styles.textarea, className].join(" ")} {...props} />

      {error && <span className={styles.error}>{error}</span>}
    </label>
  );
}