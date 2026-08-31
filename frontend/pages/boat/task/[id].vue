<template>
  <BaseContainer v-if="task" class="pb-16">
    <div class="mb-4">
      <NuxtLink to="/boat/tasks" class="inline-flex items-center text-sm text-muted-foreground hover:text-foreground">
        <MdiArrowLeft class="mr-1 size-4" />
        {{ $t("boat.tasks.title") }}
      </NuxtLink>
    </div>

    <BaseCard class="p-4">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <h1 class="text-xl font-semibold" :class="{ 'text-muted-foreground line-through': isDone }">
            {{ task.title }}
          </h1>
          <p v-if="task.description" class="mt-2 whitespace-pre-wrap text-sm text-muted-foreground">
            {{ task.description }}
          </p>
        </div>
        <!-- Normal is the default and carries no information; showing it just
             adds noise to a screen read at arm's length. -->
        <Badge v-if="task.priority !== 'normal'" :variant="task.priority === 'high' ? 'destructive' : 'secondary'">
          {{ task.priority }}
        </Badge>
      </div>

      <dl class="mt-4 grid gap-x-4 gap-y-2 text-sm sm:grid-cols-2">
        <div>
          <dt class="text-muted-foreground">
            {{ $t("boat.tasks.field_status") }}
          </dt>
          <dd>{{ task.status }}</dd>
        </div>
        <div v-if="task.dueDate">
          <dt class="text-muted-foreground">
            {{ $t("boat.tasks.field_due") }}
          </dt>
          <dd :class="{ 'font-medium text-destructive': isOverdue }">
            {{ formatDate(task.dueDate) }}
          </dd>
        </div>
        <div v-if="assigneeName">
          <dt class="text-muted-foreground">
            {{ $t("boat.tasks.field_assignee") }}
          </dt>
          <dd>{{ assigneeName }}</dd>
        </div>
        <div v-if="qualificationName">
          <dt class="text-muted-foreground">
            {{ $t("boat.tasks.field_qualification") }}
          </dt>
          <dd>{{ qualificationName }}</dd>
        </div>
        <div v-if="linkedEntity">
          <dt class="text-muted-foreground">
            {{ $t("boat.tasks.field_entity") }}
          </dt>
          <dd>
            <NuxtLink :to="`/item/${task.entityId}`" class="underline">{{ linkedEntity }}</NuxtLink>
          </dd>
        </div>
      </dl>

      <div class="mt-5 flex flex-wrap gap-2">
        <Button v-if="!isDone" @click="openDialog(DialogID.BoatTaskComplete)">
          <MdiCheck class="mr-1 size-4" />
          {{ $t("boat.tasks.complete") }}
        </Button>
        <Button variant="outline" @click="openDialog(DialogID.BoatTaskForm)">{{ $t("global.edit") }}</Button>
        <Button variant="outline" class="text-destructive" @click="confirmDelete">{{ $t("global.delete") }}</Button>
      </div>
    </BaseCard>

    <!-- The ship's record. Kept on the task rather than a separate log so the
         history is where you already are when you ask "when was this last done?" -->
    <BaseSectionHeader class="mb-2 mt-6">{{ $t("boat.tasks.history") }}</BaseSectionHeader>
    <div
      v-if="completions.length === 0"
      class="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground"
    >
      {{ $t("boat.tasks.no_history") }}
    </div>
    <ul v-else class="space-y-2">
      <li v-for="entry in completions" :key="entry.id" class="rounded-lg border p-3 text-sm">
        <div class="flex justify-between gap-2">
          <span class="font-medium">{{ crewName(entry.completedByUserId) ?? $t("boat.tasks.unknown_crew") }}</span>
          <span class="text-muted-foreground">{{ formatDate(entry.completedAt) }}</span>
        </div>
        <p v-if="entry.notes" class="mt-1 whitespace-pre-wrap text-muted-foreground">
          {{ entry.notes }}
        </p>
      </li>
    </ul>

    <BoatTaskFormDialog :task="task" :crew="crewList" :qualifications="qualificationList" @saved="reload()" />

    <BaseModal :dialog-id="DialogID.BoatTaskComplete" :title="$t('boat.tasks.complete')">
      <FormTextArea v-model="completionNotes" :label="$t('boat.tasks.completion_notes')" :max-length="2500" />
      <div class="mt-3 flex flex-row-reverse gap-2">
        <Button :disabled="completing" @click="complete">{{ $t("boat.tasks.mark_done") }}</Button>
        <Button variant="outline" :disabled="completing" @click="closeDialog(DialogID.BoatTaskComplete)">
          {{ $t("global.cancel") }}
        </Button>
      </div>
    </BaseModal>
  </BaseContainer>
</template>

<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import MdiArrowLeft from "~icons/mdi/arrow-left";
  import MdiCheck from "~icons/mdi/check";
  import { toast } from "@/components/ui/sonner";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseCard from "@/components/Base/Card.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import { Badge } from "@/components/ui/badge";
  import { Button } from "@/components/ui/button";
  import BaseModal from "@/components/App/CreateModal.vue";
  import { DialogID } from "@/components/ui/dialog-provider/utils";
  import { useDialog } from "@/components/ui/dialog-provider";
  import FormTextArea from "@/components/Form/TextArea.vue";
  import BoatTaskFormDialog from "@/components/Boat/TaskFormDialog.vue";
  import type { TaskCompletionOut } from "~~/lib/api/types/data-contracts";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();
  const route = useRoute();
  const router = useRouter();
  const api = useUserApi();

  const taskId = computed(() => route.params.id as string);

  const { openDialog, closeDialog } = useDialog();

  const completing = ref(false);
  const completionNotes = ref("");
  const completions = ref<TaskCompletionOut[]>([]);

  const { data: taskData, refresh: refreshTask } = useAsyncData(`boat-task-${taskId.value}`, async () => {
    const { data, error } = await api.boat.getTask(taskId.value);
    return error ? null : data;
  });

  const { data: crew } = useAsyncData("boat-crew", async () => {
    const { data, error } = await api.group.getMembers();
    return error ? [] : data;
  });

  const { data: qualifications } = useAsyncData("boat-qualifications", async () => {
    const { data, error } = await api.boat.getQualifications();
    return error ? [] : data;
  });

  // Narrow the async refs so the template never handles undefined; vue-tsc in
  // this project does not unwrap them reliably otherwise.
  const task = computed(() => taskData.value ?? null);
  const crewList = computed(() => crew.value ?? []);
  const qualificationList = computed(() => qualifications.value ?? []);

  // A getter rather than a computed: useHead's ResolvableTitle accepts
  // () => string but not ComputedRef, which is what upstream's templates.vue
  // trips over.
  useHead({
    title: () => `Boatbox | ${task.value?.title ?? t("boat.tasks.title")}`,
  });

  async function loadCompletions() {
    const { data, error } = await api.boat.getTaskCompletions(taskId.value);
    completions.value = error ? [] : data;
  }
  onMounted(loadCompletions);

  async function reload() {
    await refreshTask();
    await loadCompletions();
  }

  const isDone = computed(() => task.value?.status === "done" || task.value?.status === "cancelled");

  const isOverdue = computed(() => {
    if (!task.value?.dueDate || isDone.value) return false;
    return new Date(task.value.dueDate) < new Date();
  });

  const assigneeName = computed(() => crewName(task.value?.assignedUserId));
  const qualificationName = computed(
    () => qualificationList.value.find(q => q.id === task.value?.requiredQualificationId)?.name
  );

  // The linked item lives in the inventory domain, so it is a separate lookup —
  // there is no join across the two ent packages.
  const linkedEntity = ref<string | undefined>();
  watchEffect(async () => {
    if (!task.value?.entityId) {
      linkedEntity.value = undefined;
      return;
    }
    const { data, error } = await api.items.get(task.value.entityId);
    linkedEntity.value = error ? undefined : data.name;
  });

  function crewName(userId?: string): string | undefined {
    if (!userId) return undefined;
    return crewList.value.find(member => member.id === userId)?.name;
  }

  function formatDate(value: string | Date): string {
    return new Date(value).toLocaleDateString(undefined, {
      day: "numeric",
      month: "short",
      year: "numeric",
    });
  }

  async function complete() {
    completing.value = true;
    const { error } = await api.boat.completeTask(taskId.value, {
      notes: completionNotes.value,
    } as never);
    completing.value = false;

    if (error) {
      toast.error(t("boat.tasks.complete_failed"));
      return;
    }

    toast.success(t("boat.tasks.completed"));
    completionNotes.value = "";
    closeDialog(DialogID.BoatTaskComplete);
    await reload();
  }

  async function confirmDelete() {
    if (!confirm(t("boat.tasks.delete_confirm"))) return;

    const { error } = await api.boat.deleteTask(taskId.value);
    if (error) {
      toast.error(t("boat.tasks.delete_failed"));
      return;
    }
    toast.success(t("boat.tasks.deleted"));
    router.push("/boat/tasks");
  }
</script>
