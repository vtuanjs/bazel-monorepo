"use client";

import { SearchOutlined } from "@ant-design/icons";
import { Input } from "antd";
import type { InputProps } from "antd";
// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";
import { useEffect, useRef, useState, type ChangeEvent } from "react";

export interface SearchProps extends Omit<InputProps, "onChange" | "value"> {
  /** Initial text value. */
  defaultValue?: string;
  /** Fires after the user stops typing for `delay` ms. */
  onSearch?: (value: string) => void;
  /** Debounce window in ms (default 400). */
  delay?: number;
}

/**
 * Search is a debounced text input with a trailing search icon. It only calls
 * `onSearch` after the user pauses, so list queries don't fire per keystroke.
 */
export function Search({
  defaultValue = "",
  onSearch,
  delay = 400,
  ...rest
}: SearchProps) {
  const [value, setValue] = useState(defaultValue);
  // Keep the latest callback without re-arming the timer when it changes.
  const onSearchRef = useRef(onSearch);
  onSearchRef.current = onSearch;

  useEffect(() => {
    const handle = setTimeout(() => onSearchRef.current?.(value), delay);
    return () => clearTimeout(handle);
  }, [value, delay]);

  return (
    <Input
      allowClear
      suffix={<SearchOutlined />}
      value={value}
      onChange={(event: ChangeEvent<HTMLInputElement>) =>
        setValue(event.target.value)
      }
      {...rest}
    />
  );
}
