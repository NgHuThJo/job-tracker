import { createFileRoute } from "@tanstack/react-router";

import { AccountPopover } from "#frontend/features/auth/components/account-popover";
import { DashboardNav } from "#frontend/features/dashbaord/components/nav";
import { AddJobDialog } from "#frontend/features/job/components/add-job-dialog";

export const Route = createFileRoute("/dashboard/")({
  component: RouteComponent,
});

function RouteComponent() {
  return (
    <main>
      <DashboardNav addJobDialog={<AddJobDialog />} accountPopover={<AccountPopover />} />
    </main>
  );
}
