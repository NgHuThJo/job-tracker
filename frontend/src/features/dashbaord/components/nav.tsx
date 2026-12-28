import { Link } from "@tanstack/react-router";
import type { ComponentProps, ReactNode } from "react";
<<<<<<< HEAD

import { Logo } from "#frontend/assets/icons/logo";
=======
import type { JSX } from "react/jsx-runtime";
>>>>>>> feat/create-base-components

const linkArray = [
  {
    to: "/dashboard",
    label: "Board",
  },
  {
    to: "/calendar",
    label: "Calendar",
  },
  {
    to: "/insights",
    label: "Insights",
  },
] as const;

type DashboardProps = ComponentProps<"nav"> & {
  addJobDialog: ReactNode;
  accountPopover: ReactNode;
};

export function DashboardNav({ addJobDialog, accountPopover, className = "" }: DashboardProps) {
  return (
    <nav
      className={`flex flex-1 items-center justify-between gap-4 bg-background p-8 ${className}`}
    >
      <div className="flex items-center justify-center gap-2">
        <Logo />
        <span>Job Tracker</span>
      </div>
      <div className="flex gap-6">
        {linkArray.map(({ to, label }) => (
          <Link to={to} key={to}>
            {label}
          </Link>
        ))}
      </div>
      <div className="flex gap-6">
        {addJobDialog}
        {accountPopover}
      </div>
    </nav>
  );
}
