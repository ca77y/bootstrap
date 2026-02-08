import { createRootRoute, createRoute, createRouter } from "@tanstack/react-router";
import { AppLayout } from "@/components/layout/AppLayout";
import { HomePage } from "@/pages/HomePage";
import { ToolkitPage } from "@/pages/ToolkitPage";

const rootRoute = createRootRoute({
  component: AppLayout,
});

const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: HomePage,
});

const toolkitRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/toolkit",
  component: ToolkitPage,
});

const routeTree = rootRoute.addChildren([homeRoute, toolkitRoute]);

export const router = createRouter({
  routeTree,
  defaultPreload: "intent",
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
