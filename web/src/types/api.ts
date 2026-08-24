export type TaskStatus = 'open'|'invited'|'scheduled'|'in_progress'|'paused'|'completed'|'disputed'|'cancelled'
export interface Task { id: string; skill: string; status: TaskStatus; durationMin: number }
