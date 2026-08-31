<template>
  <NuxtLink
    :to="`/boat/task/${task.id}`"
    class="block rounded-lg border bg-card p-4 transition-colors hover:bg-accent/50 active:bg-accent"
  >
    <div class="flex items-start justify-between gap-3">
      <div class="min-w-0 flex-1">
        <p class="truncate font-medium" :class="{ 'text-muted-foreground line-through': isDone }">
          {{ task.title }}
        </p>
        <p v-if="task.description" class="mt-1 line-clamp-2 text-sm text-muted-foreground">
          {{ task.description }}
        </p>
      </div>
      <Badge v-if="task.priority !== 'normal'" :variant="task.priority === 'high' ? 'destructive' : 'secondary'">
        {{ task.priority }}
      </Badge>
    </div>

    <div class="mt-3 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
      <span v-if="task.dueDate" :class="{ 'font-medium text-destructive': isOverdue }">
        {{ isOverdue ? "Overdue" : "Due" }} {{ formatDue(task.dueDate) }}
      </span>
      <span v-if="assigneeName">{{ assigneeName }}</span>
      <span v-if="qualificationName" class="inline-flex items-center gap-1">
        <MdiCertificate class="size-3.5" />
        {{ qualificationName }}
      </span>
      <Badge v-if="isDone" variant="outline">done</Badge>
    </div>
  </NuxtLink>
</template>

<script setup lang="ts">
  import MdiCertificate from "~icons/mdi/certificate-outline";
  import { Badge } from "@/components/ui/badge";
  import type { TaskOut } from "~~/lib/api/types/data-contracts";

  const props = defineProps<{
    task: TaskOut;
    assigneeName?: string;
    qualificationName?: string;
  }>();

  const isDone = computed(() => props.task.status === "done" || props.task.status === "cancelled");

  const isOverdue = computed(() => {
    if (!props.task.dueDate || isDone.value) return false;
    return new Date(props.task.dueDate) < new Date();
  });

  // Relative for the near term ("in 3 days"), absolute beyond that. On a boat
  // the useful question is almost always "is this now, soon, or later".
  function formatDue(value: string): string {
    const due = new Date(value);
    const days = Math.round((due.getTime() - Date.now()) / 86_400_000);

    if (days === 0) return "today";
    if (days === 1) return "tomorrow";
    if (days === -1) return "yesterday";
    if (days > 1 && days <= 14) return `in ${days} days`;
    if (days < -1 && days >= -14) return `${Math.abs(days)} days ago`;

    return due.toLocaleDateString(undefined, {
      day: "numeric",
      month: "short",
      year: "numeric",
    });
  }
</script>
