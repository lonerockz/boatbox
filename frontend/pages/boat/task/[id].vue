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
        <Button v-if="!isDone" @click="openComplete">
          <MdiCheck class="mr-1 size-4" />
          {{ $t("boat.tasks.complete") }}
        </Button>
        <Button variant="outline" @click="openDialog(DialogID.BoatTaskForm)">{{ $t("global.edit") }}</Button>
        <Button variant="outline" class="text-destructive" @click="confirmDelete">{{ $t("global.delete") }}</Button>
      </div>
    </BaseCard>

    <!-- Advisory only: this never stops you completing the job. It exists so
         nothing is a surprise, not to argue with the crew. -->
    <div v-if="blockedAny" class="mt-4 rounded-lg border border-amber-500/50 bg-amber-500/10 p-4">
      <p class="mb-2 flex items-center gap-2 font-medium">
        <MdiAlert class="size-4" />
        {{ $t("boat.blocked.title") }}
      </p>
      <ul class="space-y-1 text-sm">
        <li v-for="d in blocked?.dependencies ?? []" :key="d.id">
          {{ $t("boat.blocked.waiting_on", { title: d.title }) }}
        </li>
        <li v-for="st in blocked?.subtasks ?? []" :key="st.id">
          {{ $t("boat.blocked.subtask_open", { title: st.title }) }}
        </li>
        <li v-for="p in blocked?.parts ?? []" :key="p.entityId">
          {{ $t("boat.blocked.short_part", { name: p.name, required: p.required, available: p.available }) }}
        </li>
      </ul>
      <p class="mt-2 text-xs text-muted-foreground">{{ $t("boat.blocked.advisory") }}</p>
    </div>

    <!-- Required parts -->
    <BaseSectionHeader class="mb-2 mt-6">{{ $t("boat.parts.required") }}</BaseSectionHeader>
    <BaseCard class="p-4">
      <BoatPartsEditor v-model="requiredParts" :empty-text="$t('boat.parts.none_required')" />
      <div class="mt-3 flex flex-row-reverse">
        <Button size="sm" variant="outline" :disabled="savingParts" @click="saveParts">
          {{ $t("boat.parts.save") }}
        </Button>
      </div>
    </BaseCard>

    <!-- Prerequisites -->
    <BaseSectionHeader class="mb-2 mt-6">{{ $t("boat.deps.title") }}</BaseSectionHeader>
    <BaseCard class="p-4">
      <ul v-if="dependencies.length" class="mb-3 divide-y">
        <li v-for="d in dependencies" :key="d.id" class="flex items-center justify-between gap-2 py-2 text-sm">
          <NuxtLink :to="`/boat/task/${d.dependsOnTaskId}`" class="min-w-0 truncate hover:underline">
            {{ d.dependsOnTitle }}
          </NuxtLink>
          <div class="flex shrink-0 items-center gap-2">
            <Badge variant="outline">{{ d.dependsOnStatus }}</Badge>
            <Button variant="ghost" size="icon" class="size-7" @click="removeDependency(d.id)">
              <MdiClose class="size-3.5" />
            </Button>
          </div>
        </li>
      </ul>
      <p v-else class="mb-3 text-sm text-muted-foreground">{{ $t("boat.deps.none") }}</p>

      <div class="flex items-center gap-2">
        <Select v-model="newDependencyId">
          <SelectTrigger class="flex-1"><SelectValue :placeholder="$t('boat.deps.add_placeholder')" /></SelectTrigger>
          <SelectContent>
            <SelectItem v-for="c in dependencyCandidates" :key="c.id" :value="c.id">{{ c.title }}</SelectItem>
          </SelectContent>
        </Select>
        <Button size="sm" variant="outline" :disabled="!newDependencyId" @click="addDependency">
          {{ $t("global.add") }}
        </Button>
      </div>
    </BaseCard>

    <!-- Sub-tasks -->
    <BaseSectionHeader v-if="subtasks.length" class="mb-2 mt-6">{{ $t("boat.subtasks.title") }}</BaseSectionHeader>
    <ul v-if="subtasks.length" class="space-y-2">
      <li v-for="st in subtasks" :key="st.id">
        <BoatTaskCard :task="st" />
      </li>
    </ul>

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
      <!-- Pre-filled from the requirements but fully editable: the crew may have
           used fewer, more, or something nobody predicted. -->
      <BoatPartsEditor v-model="partsUsed" :label="$t('boat.parts.used')" :empty-text="$t('boat.parts.none_used')" />
      <FormTextArea
        v-model="completionNotes"
        class="mt-3"
        :label="$t('boat.tasks.completion_notes')"
        :max-length="2500"
      />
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
  import MdiAlert from "~icons/mdi/alert-outline";
  import MdiClose from "~icons/mdi/close";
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
  import BoatTaskCard from "@/components/Boat/TaskCard.vue";
  import BoatPartsEditor, { type PartRow } from "@/components/Boat/PartsEditor.vue";
  import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
  import type {
    ServiceBlockedReasons,
    TaskCompletionOut,
    TaskDependencyOut,
    TaskOut,
  } from "~~/lib/api/types/data-contracts";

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
  const blocked = ref<ServiceBlockedReasons | null>(null);
  const subtasks = ref<TaskOut[]>([]);
  const dependencies = ref<TaskDependencyOut[]>([]);
  const requiredParts = ref<PartRow[]>([]);
  const partsUsed = ref<PartRow[]>([]);
  const newDependencyId = ref("");
  const savingParts = ref(false);
  const allTasks = ref<TaskOut[]>([]);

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

  // One place to reload everything the page shows, so an action never leaves
  // half the screen stale.
  async function loadGraph() {
    const [b, st, deps, parts, all] = await Promise.all([
      api.boat.getTaskBlocked(taskId.value),
      api.boat.getTaskSubtasks(taskId.value),
      api.boat.getTaskDependencies(taskId.value),
      api.boat.getTaskParts(taskId.value),
      api.boat.getTasks(),
    ]);

    blocked.value = b.error ? null : b.data;
    subtasks.value = st.error ? [] : st.data;
    dependencies.value = deps.error ? [] : deps.data;
    allTasks.value = all.error ? [] : all.data;
    requiredParts.value = parts.error
      ? []
      : parts.data.map(p => ({ entityId: p.entityId, name: p.entityName, quantity: p.quantity }));
  }

  onMounted(loadGraph);

  async function reload() {
    await refreshTask();
    await loadCompletions();
    await loadGraph();
  }

  const blockedAny = computed(() => {
    const b = blocked.value;
    if (!b) return false;
    return (b.dependencies?.length ?? 0) > 0 || (b.subtasks?.length ?? 0) > 0 || (b.parts?.length ?? 0) > 0;
  });

  // Anything except this task and its existing prerequisites. The server rejects
  // cycles with 422; this only keeps the obvious cases out of the list.
  const dependencyCandidates = computed(() => {
    const taken = new Set(dependencies.value.map(d => d.dependsOnTaskId));
    return allTasks.value.filter(t => t.id !== taskId.value && !taken.has(t.id));
  });

  async function addDependency() {
    const { error } = await api.boat.addTaskDependency(taskId.value, newDependencyId.value);
    if (error) {
      // 422 means it would close a loop.
      toast.error(t("boat.deps.add_failed"));
      return;
    }
    newDependencyId.value = "";
    await loadGraph();
  }

  async function removeDependency(id: string) {
    const { error } = await api.boat.removeTaskDependency(id);
    if (error) {
      toast.error(t("boat.deps.remove_failed"));
      return;
    }
    await loadGraph();
  }

  async function saveParts() {
    savingParts.value = true;
    const { error } = await api.boat.setTaskParts(
      taskId.value,
      requiredParts.value.map(p => ({ entityId: p.entityId, quantity: p.quantity }))
    );
    savingParts.value = false;

    if (error) {
      toast.error(t("boat.parts.save_failed"));
      return;
    }
    toast.success(t("boat.parts.saved"));
    await loadGraph();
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

  function openComplete() {
    // Start from what the job expected to need; the crew corrects it.
    partsUsed.value = requiredParts.value.map(p => ({ ...p }));
    openDialog(DialogID.BoatTaskComplete);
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
