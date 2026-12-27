import { Button } from "#frontend/shared/primitives/button";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "#frontend/shared/primitives/dialog";

export function AddJobDialog() {
  return (
    <Dialog>
      <DialogTrigger
        render={
          <Button variant="link" size="sm">
            Add Job
          </Button>
        }
      />
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add job</DialogTitle>
        </DialogHeader>
        <p>Lorem ipsum dolor sit amet consectetur, adipisicing elit. Quisquam, iusto?</p>
      </DialogContent>
    </Dialog>
  );
}
