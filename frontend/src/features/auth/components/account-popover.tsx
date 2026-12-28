import { Button } from "#frontend/shared/primitives/button";
import {
  Popover,
  PopoverContent,
  PopoverDescription,
  PopoverHeader,
  PopoverTitle,
  PopoverTrigger,
} from "#frontend/shared/primitives/popover";

export function AccountPopover() {
  return (
    <Popover>
      <PopoverTrigger render={<Button variant="outline" />}>User</PopoverTrigger>
      <PopoverContent>
        <PopoverHeader>
          <PopoverTitle>Signed in as</PopoverTitle>
          <PopoverDescription>Some placeholder for email address</PopoverDescription>
        </PopoverHeader>
      </PopoverContent>
    </Popover>
  );
}
