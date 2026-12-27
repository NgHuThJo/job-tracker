import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import { DashboardNav } from "#frontend/features/dashbaord/components/nav";
import { Button } from "#frontend/shared/primitives/button";

export const Route = createFileRoute("/dashboard/")({
  component: RouteComponent,
});

const wordArray = ["hey, world", "hi, world", "new word"];
let counter = 0;

function RouteComponent() {
  const [word, setWord] = useState(() => "Hello, world!");

  const clickHandler = () => {
    const currentIndex = counter % wordArray.length;

    if (wordArray[currentIndex] != undefined) {
      setWord(wordArray[currentIndex]);
      console.count("current counter");
      counter++;
    }
  };

  return (
    <div>
      <DashboardNav />
    </div>
  );
}
