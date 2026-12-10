import { createFileRoute, Navigate, useLocation } from "@tanstack/react-router";

export const Route = createFileRoute("/")({
  component: Index,
});

// Note: this can end up in an infinite redirect loop, which
// exhausts browser memory by pushing new history states faster than
// the browser's garbage collector can clear them, freezing UI and
// spiking RAM usage
function Index() {
  // const currentLocation = useLocation();

  // return (
  //   <Navigate
  //     to={currentLocation.pathname === "/" ? "/dashboard" : currentLocation.pathname}
  //     replace
  //   />
  // );
}
