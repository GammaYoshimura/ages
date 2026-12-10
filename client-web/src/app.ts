export interface AppContent {
  title: string;
  status: string;
}

export function appContent(): AppContent {
  return {
    title: "Edades",
    status: "Cliente web preparado",
  };
}
