import { format } from "date-fns";
import { CalendarIcon } from "lucide-react";
import { useState } from "react";

import type { JobStatus } from "#frontend/shared/client";
import { Button } from "#frontend/shared/primitives/button";
import { Calendar } from "#frontend/shared/primitives/calendar";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "#frontend/shared/primitives/dialog";
import { Field, FieldError, FieldGroup, FieldLabel } from "#frontend/shared/primitives/field";
import { Input } from "#frontend/shared/primitives/input";
import { Popover, PopoverContent, PopoverTrigger } from "#frontend/shared/primitives/popover";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectTrigger,
  SelectValue,
} from "#frontend/shared/primitives/select";
import { capitalizeFirstLetter } from "#frontend/shared/utils/string";

const jobStatuses: JobStatus[] = ["wishlist", "applied", "interview", "offer", "rejected"];

export function AddJobDialog() {
  const [applicationDate, setApplicationDate] = useState<Date>();
  const [deadline, setDeadline] = useState<Date>();

  return (
    <Dialog>
      <DialogTrigger
        render={
          <Button variant="link" size="sm" className="text-accent">
            Add Job
          </Button>
        }
      />
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Add job</DialogTitle>
        </DialogHeader>
        <form>
          <FieldGroup>
            <Field>
              <FieldLabel>Company</FieldLabel>
              <Input placeholder="e.g. Acme inc." />
              <FieldError>Company name required</FieldError>
            </Field>
            <Field>
              <FieldLabel>Role</FieldLabel>
              <Input placeholder="e.g. Software engineer" />
              <FieldError>Role required</FieldError>
            </Field>
            <Field>
              <FieldLabel>Job URL</FieldLabel>
              <Input placeholder="https://..." />
            </Field>
            <Field>
              <FieldLabel>Status</FieldLabel>
              <Select>
                <SelectTrigger>
                  <SelectValue placeholder="Select status" />
                </SelectTrigger>
                <SelectContent>
                  <SelectGroup>
                    <SelectLabel>Job statuses</SelectLabel>
                    {jobStatuses.map((status) => (
                      <SelectItem key={status} value={capitalizeFirstLetter(status)}>
                        {capitalizeFirstLetter(status)}
                      </SelectItem>
                    ))}
                  </SelectGroup>
                </SelectContent>
              </Select>
            </Field>
            <Field>
              <FieldLabel>Date Applied</FieldLabel>
              <Popover>
                <PopoverTrigger render={<Button variant="outline" data-empty={!applicationDate} />}>
                  <CalendarIcon />
                  {applicationDate ? format(applicationDate, "PPP") : <span>Pick a date</span>}
                </PopoverTrigger>
                <PopoverContent>
                  <Calendar
                    mode="single"
                    selected={applicationDate}
                    onSelect={setApplicationDate}
                    defaultMonth={applicationDate}
                  />
                </PopoverContent>
              </Popover>
              <FieldError>Please choose the application date</FieldError>
            </Field>
            <Field>
              <FieldLabel>Salary min ($)</FieldLabel>
              <Input type="number" placeholder="e.g. 60000" />
              <FieldError>Please enter a valid number</FieldError>
            </Field>
            <Field>
              <FieldLabel>Salary max ($)</FieldLabel>
              <Input type="number" placeholder="e.g 120000" />
              <FieldError>Please enter a valid number</FieldError>
            </Field>
            <Field>
              <FieldLabel>Location</FieldLabel>
              <Input placeholder="e.g. Berlin" />
            </Field>
            <Field>
              <FieldLabel>Deadline</FieldLabel>
              <Popover>
                <PopoverTrigger render={<Button variant="outline" data-empty={!deadline} />}>
                  <CalendarIcon />
                  {deadline ? format(deadline, "PPP") : <span>Pick a date</span>}
                </PopoverTrigger>
                <PopoverContent>
                  <Calendar
                    mode="single"
                    selected={deadline}
                    onSelect={setDeadline}
                    defaultMonth={deadline}
                  />
                </PopoverContent>
              </Popover>
            </Field>
          </FieldGroup>
        </form>
      </DialogContent>
    </Dialog>
  );
}
