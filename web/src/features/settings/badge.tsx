import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Icon, type IconName } from "../../ui/icon";

export const LinkBadge = ({
  tone,
  icon,
  to,
  children,
}: {
  tone: "warn" | "bad";
  icon: IconName;
  to: string;
  children: ReactNode;
}) => (
  <Link to={to} className="min-h-12 inline-flex items-center no-underline">
    <span className={`hz-badge ${tone}`}>
      <Icon name={icon} />
      {children}
    </span>
  </Link>
);
