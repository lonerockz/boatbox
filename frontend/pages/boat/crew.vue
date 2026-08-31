<template>
  <BaseContainer class="pb-16">
    <BaseSectionHeader class="mb-4">
      {{ $t("boat.crew.title") }}
      <template #description>{{ $t("boat.crew.description") }}</template>
    </BaseSectionHeader>

    <!-- Qualifications first: they must exist before anyone can be signed off. -->
    <BaseCard class="mb-6 p-4">
      <div class="mb-3 flex items-center justify-between">
        <h2 class="font-medium">{{ $t("boat.crew.qualifications") }}</h2>
        <Button size="sm" variant="outline" @click="openDialog(DialogID.BoatQualificationCreate)">
          <MdiPlus class="mr-1 size-4" />
          {{ $t("global.create") }}
        </Button>
      </div>

      <p v-if="qualificationList.length === 0" class="text-sm text-muted-foreground">
        {{ $t("boat.crew.no_qualifications") }}
      </p>
      <ul v-else class="divide-y">
        <li v-for="q in qualificationList" :key="q.id" class="flex items-center justify-between gap-3 py-2">
          <div class="min-w-0">
            <p class="truncate font-medium">{{ q.name }}</p>
            <p v-if="q.description" class="truncate text-sm text-muted-foreground">
              {{ q.description }}
            </p>
          </div>
          <Button variant="ghost" size="icon" class="text-destructive" @click="deleteQualification(q)">
            <MdiDelete class="size-4" />
          </Button>
        </li>
      </ul>
    </BaseCard>

    <!-- One card per crew member, showing what they hold and what has lapsed. -->
    <div class="space-y-4">
      <BaseCard v-for="member in crewList" :key="member.id" class="p-4">
        <div class="mb-3 flex items-center justify-between gap-3">
          <div class="min-w-0">
            <p class="truncate font-medium">{{ member.name }}</p>
            <p class="truncate text-sm text-muted-foreground">
              {{ member.email }}
            </p>
          </div>
          <Button size="sm" variant="outline" :disabled="qualificationList.length === 0" @click="openGrant(member.id)">
            {{ $t("boat.crew.sign_off") }}
          </Button>
        </div>

        <p v-if="signOffsFor(member.id).length === 0" class="text-sm text-muted-foreground">
          {{ $t("boat.crew.no_sign_offs") }}
        </p>
        <ul v-else class="flex flex-wrap gap-2">
          <li
            v-for="s in signOffsFor(member.id)"
            :key="s.id"
            class="inline-flex items-center gap-2 rounded-full border py-1 pl-3 pr-1 text-sm"
            :class="s.expired ? 'border-destructive/50 text-destructive' : ''"
          >
            <span>{{ s.qualificationName }}</span>
            <span v-if="s.expiresAt" class="text-xs opacity-75">
              {{ s.expired ? $t("boat.crew.expired") : $t("boat.crew.expires") }}
              {{ formatDate(s.expiresAt) }}
            </span>
            <Button variant="ghost" size="icon" class="size-6" @click="revoke(s)">
              <MdiClose class="size-3" />
            </Button>
          </li>
        </ul>
      </BaseCard>
    </div>

    <!-- Create qualification -->
    <BaseModal :dialog-id="DialogID.BoatQualificationCreate" :title="$t('boat.crew.new_qualification')">
      <form class="flex min-w-0 flex-col gap-3" @submit.prevent="createQualification">
        <FormTextField
          v-model="qualForm.name"
          :label="$t('boat.crew.qualification_name')"
          :max-length="255"
          :autofocus="true"
        />
        <FormTextArea
          v-model="qualForm.description"
          :label="$t('boat.crew.qualification_description')"
          :max-length="1000"
        />
        <div class="mt-2 flex flex-row-reverse gap-2">
          <Button type="submit" :disabled="!qualForm.name.trim()">{{ $t("global.create") }}</Button>
          <Button type="button" variant="outline" @click="closeDialog(DialogID.BoatQualificationCreate)">
            {{ $t("global.cancel") }}
          </Button>
        </div>
      </form>
    </BaseModal>

    <!-- Sign a crew member off -->
    <BaseModal :dialog-id="DialogID.BoatCrewSignOff" :title="$t('boat.crew.sign_off')">
      <form class="flex min-w-0 flex-col gap-3" @submit.prevent="grant">
        <div class="flex flex-col gap-1.5">
          <Label>{{ $t("boat.crew.qualification") }}</Label>
          <Select v-model="grantForm.qualificationId">
            <SelectTrigger><SelectValue :placeholder="$t('boat.crew.choose_qualification')" /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="q in qualificationList" :key="q.id" :value="q.id">{{ q.name }}</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <FormDatePicker v-model="grantForm.expiresAt" :label="$t('boat.crew.expires_optional')" :date-only="true" />
        <p class="-mt-1 text-xs text-muted-foreground">
          {{ $t("boat.crew.expiry_hint") }}
        </p>

        <FormTextArea v-model="grantForm.notes" :label="$t('boat.crew.notes')" :max-length="1000" />

        <div class="mt-2 flex flex-row-reverse gap-2">
          <Button type="submit" :disabled="!grantForm.qualificationId">{{ $t("boat.crew.sign_off") }}</Button>
          <Button type="button" variant="outline" @click="closeDialog(DialogID.BoatCrewSignOff)">
            {{ $t("global.cancel") }}
          </Button>
        </div>
      </form>
    </BaseModal>
  </BaseContainer>
</template>

<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import MdiPlus from "~icons/mdi/plus";
  import MdiDelete from "~icons/mdi/delete";
  import MdiClose from "~icons/mdi/close";
  import { toast } from "@/components/ui/sonner";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseCard from "@/components/Base/Card.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import { Button } from "@/components/ui/button";
  import { Label } from "@/components/ui/label";
  import BaseModal from "@/components/App/CreateModal.vue";
  import { DialogID } from "@/components/ui/dialog-provider/utils";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
  import FormTextField from "@/components/Form/TextField.vue";
  import FormTextArea from "@/components/Form/TextArea.vue";
  import FormDatePicker from "@/components/Form/DatePicker.vue";
  import type { CrewQualificationOut, QualificationOut } from "~~/lib/api/types/data-contracts";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();
  useHead({ title: "Boatbox | " + t("boat.crew.title") });

  const api = useUserApi();
  const { openDialog, closeDialog } = useDialog();

  const qualForm = reactive({ name: "", description: "" });
  const grantForm = reactive({
    userId: "",
    qualificationId: "",
    expiresAt: "" as string | Date | null,
    notes: "",
  });

  const { data: crew } = useAsyncData("boat-crew", async () => {
    const { data, error } = await api.group.getMembers();
    return error ? [] : data;
  });

  const { data: qualifications, refresh: refreshQualifications } = useAsyncData("boat-qualifications", async () => {
    const { data, error } = await api.boat.getQualifications();
    return error ? [] : data;
  });

  // Narrow the async refs once so the template never sees undefined.
  const crewList = computed(() => crew.value ?? []);
  const qualificationList = computed(() => qualifications.value ?? []);

  const signOffs = ref<CrewQualificationOut[]>([]);
  async function loadSignOffs() {
    const { data, error } = await api.boat.getCrewQualifications();
    signOffs.value = error ? [] : data;
  }
  onMounted(loadSignOffs);

  function signOffsFor(userId: string) {
    return signOffs.value.filter(s => s.userId === userId);
  }

  function formatDate(value: string | Date): string {
    return new Date(value).toLocaleDateString(undefined, {
      day: "numeric",
      month: "short",
      year: "numeric",
    });
  }

  async function createQualification() {
    const { error } = await api.boat.createQualification({
      name: qualForm.name.trim(),
      description: qualForm.description,
    });
    if (error) {
      toast.error(t("boat.crew.qualification_failed"));
      return;
    }
    toast.success(t("boat.crew.qualification_created"));
    qualForm.name = "";
    qualForm.description = "";
    closeDialog(DialogID.BoatQualificationCreate);
    await refreshQualifications();
  }

  async function deleteQualification(q: QualificationOut) {
    // Deleting a qualification revokes every sign-off for it and clears it from
    // any task that required it, so it is worth confirming.
    if (!confirm(t("boat.crew.qualification_delete_confirm", { name: q.name }))) return;

    const { error } = await api.boat.deleteQualification(q.id);
    if (error) {
      toast.error(t("boat.crew.qualification_delete_failed"));
      return;
    }
    await refreshQualifications();
    await loadSignOffs();
  }

  function openGrant(userId: string) {
    grantForm.userId = userId;
    grantForm.qualificationId = "";
    grantForm.expiresAt = "";
    grantForm.notes = "";
    openDialog(DialogID.BoatCrewSignOff);
  }

  async function grant() {
    const { error } = await api.boat.grantCrewQualification({
      userId: grantForm.userId,
      qualificationId: grantForm.qualificationId,
      expiresAt: grantForm.expiresAt ? new Date(grantForm.expiresAt as string).toISOString() : undefined,
      notes: grantForm.notes,
    } as never);

    if (error) {
      toast.error(t("boat.crew.sign_off_failed"));
      return;
    }
    toast.success(t("boat.crew.signed_off"));
    closeDialog(DialogID.BoatCrewSignOff);
    await loadSignOffs();
  }

  async function revoke(s: CrewQualificationOut) {
    const { error } = await api.boat.revokeCrewQualification(s.id);
    if (error) {
      toast.error(t("boat.crew.revoke_failed"));
      return;
    }
    await loadSignOffs();
  }
</script>
