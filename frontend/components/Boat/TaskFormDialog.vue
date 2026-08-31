<template>
  <BaseModal :dialog-id="DialogID.BoatTaskForm" :title="isEdit ? $t('boat.tasks.edit') : $t('boat.tasks.new')">
    <form class="flex min-w-0 flex-col gap-3" @submit.prevent="save">
      <FormTextField v-model="form.title" :label="$t('boat.tasks.field_title')" :max-length="255" :autofocus="true" />
      <FormTextArea v-model="form.description" :label="$t('boat.tasks.field_description')" :max-length="2500" />

      <div class="grid gap-3 sm:grid-cols-2">
        <div class="flex flex-col gap-1.5">
          <Label>{{ $t("boat.tasks.field_priority") }}</Label>
          <Select v-model="form.priority">
            <SelectTrigger><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="low">{{ $t("boat.priority.low") }}</SelectItem>
              <SelectItem value="normal">{{ $t("boat.priority.normal") }}</SelectItem>
              <SelectItem value="high">{{ $t("boat.priority.high") }}</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <FormDatePicker v-model="form.dueDate" :label="$t('boat.tasks.field_due')" :date-only="true" />
      </div>

      <div class="flex flex-col gap-1.5">
        <Label>{{ $t("boat.tasks.field_qualification") }}</Label>
        <Select v-model="form.requiredQualificationId">
          <SelectTrigger><SelectValue :placeholder="$t('boat.tasks.none')" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="none">{{ $t("boat.tasks.none") }}</SelectItem>
            <SelectItem v-for="q in qualificationList" :key="q.id" :value="q.id">{{ q.name }}</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <div class="flex flex-col gap-1.5">
        <Label>{{ $t("boat.subtasks.parent") }}</Label>
        <Select v-model="form.parentTaskId">
          <SelectTrigger><SelectValue :placeholder="$t('boat.subtasks.none')" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="none">{{ $t("boat.subtasks.none") }}</SelectItem>
            <SelectItem v-for="p in parentCandidates" :key="p.id" :value="p.id">{{ p.title }}</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <div class="flex flex-col gap-1.5">
        <Label>{{ $t("boat.tasks.field_assignee") }}</Label>
        <Select v-model="form.assignedUserId">
          <SelectTrigger><SelectValue :placeholder="$t('boat.tasks.unassigned')" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="none">{{ $t("boat.tasks.unassigned") }}</SelectItem>
            <SelectItem v-for="member in crewList" :key="member.id" :value="member.id">{{ member.name }}</SelectItem>
          </SelectContent>
        </Select>
        <!-- The backend refuses an assignment the crew member is not signed off
             for. Warn here rather than letting them submit and get a bare 422. -->
        <p v-if="assigneeUnqualified" class="text-xs text-destructive">
          {{ $t("boat.tasks.not_qualified_warning") }}
        </p>
      </div>

      <div class="mt-2 flex flex-row-reverse gap-2">
        <Button type="submit" :disabled="saving || !form.title.trim()">
          {{ isEdit ? $t("global.save") : $t("global.create") }}
        </Button>
        <Button type="button" variant="outline" :disabled="saving" @click="close">
          {{ $t("global.cancel") }}
        </Button>
      </div>
    </form>
  </BaseModal>
</template>

<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import BaseModal from "@/components/App/CreateModal.vue";
  import { DialogID } from "@/components/ui/dialog-provider/utils";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { Button } from "@/components/ui/button";
  import { Label } from "@/components/ui/label";
  import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
  import FormTextField from "@/components/Form/TextField.vue";
  import FormTextArea from "@/components/Form/TextArea.vue";
  import FormDatePicker from "@/components/Form/DatePicker.vue";
  import type { CrewQualificationOut, QualificationOut, TaskOut, UserSummary } from "~~/lib/api/types/data-contracts";

  const props = withDefaults(
    defineProps<{
      crew?: UserSummary[];
      qualifications?: QualificationOut[];
      /** When present the dialog edits rather than creates. */
      task?: TaskOut | null;
    }>(),
    { crew: () => [], qualifications: () => [], task: null }
  );

  const emit = defineEmits<{ saved: [] }>();

  const { t } = useI18n();
  const api = useUserApi();
  const { closeDialog } = useDialog();

  const saving = ref(false);
  const isEdit = computed(() => !!props.task);
  const crewList = computed<UserSummary[]>(() => props.crew ?? []);
  const qualificationList = computed<QualificationOut[]>(() => props.qualifications ?? []);

  // Select cannot bind an empty string, so "none" is the sentinel for "unset"
  // and is translated back at the API boundary.
  const NONE = "none";

  const form = reactive({
    title: "",
    description: "",
    priority: "normal",
    dueDate: "" as string | Date | null,
    assignedUserId: NONE,
    requiredQualificationId: NONE,
    parentTaskId: NONE,
  });

  // Every other task is a candidate parent. The server rejects a parent that is
  // the task itself or one of its descendants (422); this only removes the
  // obvious self case from the list.
  const allTasks = ref<TaskOut[]>([]);
  const parentCandidates = computed(() => allTasks.value.filter(t => t.id !== props.task?.id));

  const signOffs = ref<CrewQualificationOut[]>([]);

  const assigneeUnqualified = computed(() => {
    if (form.assignedUserId === NONE || form.requiredQualificationId === NONE) return false;
    return !signOffs.value.some(
      s => s.userId === form.assignedUserId && s.qualificationId === form.requiredQualificationId && !s.expired
    );
  });

  // Reset whenever the task being edited changes, so reopening the dialog never
  // shows the previous task's values.
  watch(
    () => props.task,
    async task => {
      const { data, error } = await api.boat.getCrewQualifications();
      signOffs.value = error ? [] : data;

      const tasks = await api.boat.getTasks();
      allTasks.value = tasks.error ? [] : tasks.data;

      form.title = task?.title ?? "";
      form.description = task?.description ?? "";
      form.priority = task?.priority ?? "normal";
      form.dueDate = task?.dueDate ?? "";
      form.assignedUserId = task?.assignedUserId || NONE;
      form.requiredQualificationId = task?.requiredQualificationId || NONE;
      form.parentTaskId = task?.parentTaskId || NONE;
    },
    { immediate: true }
  );

  function orUndefined(value: string): string | undefined {
    return value === NONE ? undefined : value;
  }

  function close() {
    closeDialog(DialogID.BoatTaskForm);
  }

  async function save() {
    saving.value = true;

    const payload = {
      title: form.title.trim(),
      description: form.description,
      priority: form.priority,
      dueDate: form.dueDate ? new Date(form.dueDate as string).toISOString() : undefined,
      assignedUserId: orUndefined(form.assignedUserId),
      requiredQualificationId: orUndefined(form.requiredQualificationId),
      parentTaskId: orUndefined(form.parentTaskId),
    };

    const { error } = props.task
      ? await api.boat.updateTask(props.task.id, {
          ...payload,
          status: props.task.status,
        } as never)
      : await api.boat.createTask(payload as never);

    saving.value = false;

    if (error) {
      // 422 here means a rule refused it: the qualification gate, or a parent
      // that would create a circular reference.
      toast.error(t("boat.tasks.save_failed"));
      return;
    }

    toast.success(isEdit.value ? t("boat.tasks.saved") : t("boat.tasks.created"));
    close();
    emit("saved");
  }
</script>
