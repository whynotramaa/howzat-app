import { useState } from "react";

export function useForm<T extends object>(initial: T) {
  const [values, setValues] = useState(initial);
  const set = (patch: Partial<T>) => setValues((now) => ({ ...now, ...patch }));
  const bind = <K extends keyof T>(name: K) => ({
    value: values[name],
    onChange: (value: T[K]) => setValues((now) => ({ ...now, [name]: value })),
  });
  return { values, set, bind };
}
