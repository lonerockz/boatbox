import { BaseAPI, route } from "../base";
import type {
  ServiceBlockedReasons,
  ServiceCompletionResult,
  CrewQualificationGrant,
  CrewQualificationOut,
  QualificationCreate,
  QualificationOut,
  TaskComplete,
  TaskCompletionOut,
  TaskCreate,
  TaskDependencyOut,
  TaskOut,
  TaskPartRequirementOut,
  TaskPartUsageOut,
  TaskUpdate,
} from "../types/data-contracts";

export type TaskFilters = {
  /** Only tasks that still need doing. */
  open?: boolean;
  assignedTo?: string;
  /** The inventory item or location a task concerns. */
  entityId?: string;
};

/** Boatbox crew and task management. Backed by /v1/boat/*. */
export class BoatApi extends BaseAPI {
  // ---------------------------------------------------------------- tasks

  getTasks(filters: TaskFilters = {}) {
    const params = new URLSearchParams();
    if (filters.open) params.set("open", "true");
    if (filters.assignedTo) params.set("assignedTo", filters.assignedTo);
    if (filters.entityId) params.set("entityId", filters.entityId);

    const qs = params.toString();
    return this.http.get<TaskOut[]>({
      url: route(`/boat/tasks${qs ? `?${qs}` : ""}`),
    });
  }

  getTask(id: string) {
    return this.http.get<TaskOut>({ url: route(`/boat/tasks/${id}`) });
  }

  createTask(body: TaskCreate) {
    return this.http.post<TaskCreate, TaskOut>({
      url: route("/boat/tasks"),
      body,
    });
  }

  updateTask(id: string, body: TaskUpdate) {
    return this.http.put<TaskUpdate, TaskOut>({
      url: route(`/boat/tasks/${id}`),
      body,
    });
  }

  deleteTask(id: string) {
    return this.http.delete<void>({ url: route(`/boat/tasks/${id}`) });
  }

  /**
   * Marks the task done, records who did it and what was used, and draws the
   * parts down from inventory. Returns stockWarnings if a count could not be
   * adjusted — the work is recorded regardless.
   */
  completeTask(id: string, body: TaskComplete) {
    return this.http.post<TaskComplete, ServiceCompletionResult>({
      url: route(`/boat/tasks/${id}/complete`),
      body,
    });
  }

  // ------------------------------------------------- graph: order and nesting

  /** Why this task is not ready. Advisory only — it never blocks completion. */
  getTaskBlocked(id: string) {
    return this.http.get<ServiceBlockedReasons>({ url: route(`/boat/tasks/${id}/blocked`) });
  }

  getTaskSubtasks(id: string) {
    return this.http.get<TaskOut[]>({ url: route(`/boat/tasks/${id}/subtasks`) });
  }

  getTaskDependencies(id: string) {
    return this.http.get<TaskDependencyOut[]>({ url: route(`/boat/tasks/${id}/dependencies`) });
  }

  /** Rejected with 422 if it would create a cycle. */
  addTaskDependency(id: string, dependsOnTaskId: string) {
    return this.http.post<{ dependsOnTaskId: string }, TaskDependencyOut>({
      url: route(`/boat/tasks/${id}/dependencies`),
      body: { dependsOnTaskId },
    });
  }

  removeTaskDependency(dependencyId: string) {
    return this.http.delete<void>({ url: route(`/boat/dependencies/${dependencyId}`) });
  }

  // ----------------------------------------------------------------- parts

  /** Parts the job expects to need, with names resolved from inventory. */
  getTaskParts(id: string) {
    return this.http.get<TaskPartRequirementOut[]>({ url: route(`/boat/tasks/${id}/parts`) });
  }

  /** Replaces the parts list wholesale. */
  setTaskParts(id: string, parts: { entityId: string; quantity: number }[]) {
    return this.http.put<{ parts: { entityId: string; quantity: number }[] }, void>({
      url: route(`/boat/tasks/${id}/parts`),
      body: { parts },
    });
  }

  /** What one completion actually consumed. */
  getCompletionParts(completionId: string) {
    return this.http.get<TaskPartUsageOut[]>({ url: route(`/boat/completions/${completionId}/parts`) });
  }

  getTaskCompletions(id: string) {
    return this.http.get<TaskCompletionOut[]>({
      url: route(`/boat/tasks/${id}/completions`),
    });
  }

  // ------------------------------------------------------- qualifications

  getQualifications() {
    return this.http.get<QualificationOut[]>({
      url: route("/boat/qualifications"),
    });
  }

  createQualification(body: QualificationCreate) {
    return this.http.post<QualificationCreate, QualificationOut>({
      url: route("/boat/qualifications"),
      body,
    });
  }

  deleteQualification(id: string) {
    return this.http.delete<void>({ url: route(`/boat/qualifications/${id}`) });
  }

  // -------------------------------------------------- crew sign-offs

  getCrewQualifications(userId?: string) {
    const qs = userId ? `?userId=${encodeURIComponent(userId)}` : "";
    return this.http.get<CrewQualificationOut[]>({
      url: route(`/boat/crew-qualifications${qs}`),
    });
  }

  /** Grants a qualification, or renews it in place if already held. */
  grantCrewQualification(body: CrewQualificationGrant) {
    return this.http.post<CrewQualificationGrant, CrewQualificationOut>({
      url: route("/boat/crew-qualifications"),
      body,
    });
  }

  revokeCrewQualification(id: string) {
    return this.http.delete<void>({
      url: route(`/boat/crew-qualifications/${id}`),
    });
  }
}
