import type { ReactNode } from "react";
import { t } from "../strings.en";
import { Logo } from "../ui/brand";
import { LinkButton } from "../ui/controls";
import { Page, type Sky } from "../ui/layout";
import { savedTheme, useTheme } from "./session";

export function PublicPage({
  title,
  sky,
  wide,
  children,
}: {
  title: string;
  sky?: Sky;
  wide?: boolean;
  children: ReactNode;
}) {
  useTheme(savedTheme() || "dark");
  return (
    <div className="hz-shell bare">
      <Page
        title={title}
        sky={sky}
        wide={wide}
        heading={
          <div className="hz-row hz-between mb-5">
            <Logo name="beside" />
            <LinkButton to="/" size="sm">
              {t.match.openApp}
            </LinkButton>
          </div>
        }
      >
        {children}
      </Page>
    </div>
  );
}
