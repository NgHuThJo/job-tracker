import { Link } from "@tanstack/react-router";
<<<<<<< HEAD
import type { PropsWithChildren } from "react";

import { LogoutPopover } from "#frontend/features/auth/components/logout-popover";
import { AddJobDialog } from "#frontend/features/job/components/add-job-dialog";
=======
import type { ComponentProps, ReactNode } from "react";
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

<<<<<<< HEAD
export function DashboardNav() {
  return (
    <nav className="flex-1 bg-background p-8">
=======
type DashboardProps = ComponentProps<"nav"> & {
  addJobDialog: ReactNode;
  accountPopover: ReactNode;
};

export function DashboardNav({ addJobDialog, accountPopover, className = "" }: DashboardProps) {
  return (
    <nav className={`flex flex-1 items-center gap-4 bg-background p-8 ${className}`}>
>>>>>>> feat/create-base-components
      {linkArray.map(({ to, label }) => (
        <Link to={to} key={to}>
          {label}
        </Link>
      ))}
<<<<<<< HEAD
      <AddJobDialog />
      <LogoutPopover />
=======
      {addJobDialog}
      {accountPopover}
>>>>>>> feat/create-base-components
    </nav>
  );
}
