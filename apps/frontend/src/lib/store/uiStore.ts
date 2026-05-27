import { create } from "zustand";
import type { Toast } from "../../components/ui/ToastHost";

const TOAST_TTL_MS = 6000;

type BackupForgeUiState = {
	realtime: {
		connected: boolean;
		lastEventAt: string | null;
		lastErrorAt: string | null;
	};
	toasts: Toast[];
	actions: {
		setRealtimeConnected: (connected: boolean) => void;
		markRealtimeEvent: () => void;
		pushToast: (toast: Omit<Toast, "id">) => void;
		removeToast: (id: string) => void;
	};
};

export const useBackupForgeUiStore = create<BackupForgeUiState>((set, get) => ({
	realtime: {
		connected: false,
		lastEventAt: null,
		lastErrorAt: null,
	},
	toasts: [],
	actions: {
		setRealtimeConnected: (connected) => {
			set((state) => ({
				realtime: {
					...state.realtime,
					connected,
					lastErrorAt: connected
						? state.realtime.lastErrorAt
						: new Date().toISOString(),
				},
			}));
		},
		markRealtimeEvent: () => {
			set((state) => ({
				realtime: {
					...state.realtime,
					lastEventAt: new Date().toISOString(),
				},
			}));
		},
		pushToast: (toast) => {
			const id = crypto.randomUUID();
			set((state) => ({
				toasts: [...state.toasts.slice(-3), { id, ...toast }],
			}));
			window.setTimeout(() => {
				get().actions.removeToast(id);
			}, TOAST_TTL_MS);
		},
		removeToast: (id) => {
			set((state) => ({
				toasts: state.toasts.filter((item) => item.id !== id),
			}));
		},
	},
}));
