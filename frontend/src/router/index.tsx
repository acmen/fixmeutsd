import React, { lazy, Suspense } from "react";
import { useRoutes, type RouteObject, Navigate } from "react-router-dom";

type Mod = () => Promise<{ default: React.ComponentType<any> }>;

const modules = import.meta.glob("../pages/**/*.tsx") as Record<string, Mod>;

/**
 * 规则（扁平）：
 * - pages/<dir>/index.tsx  => /<dir>
 * - pages/<dir>/<name>.tsx => /<dir>/<name>
 * - 忽略 layout.tsx / _layout.tsx
 * - 忽略任何子文件夹：pages/<dir>/<subdir>/** 不处理
 */
function buildFlatRoutes(): RouteObject[] {
    const routes: RouteObject[] = [];

    for (const modPath of Object.keys(modules)) {
        const rel = modPath.replace("../pages/", ""); // e.g. wallet/info.tsx
        const parts = rel.split("/");

        // 只允许两段：<dir>/<file>.tsx
        if (parts.length !== 2) continue;

        const dir = parts[0];
        const file = parts[1]; // index.tsx / info.tsx / layout.tsx

        // 忽略 layout
        if (file === "layout.tsx" || file === "_layout.tsx") continue;

        // 只处理 tsx
        if (!file.endsWith(".tsx")) continue;

        const name = file.replace(/\.tsx$/, "");

        let routePath: string;
        if (name === "index") {
            routePath = `/${dir}`;
        } else {
            routePath = `/${dir}/${name}`;
        }

        const Comp = lazy(modules[modPath]);

        routes.push({
            path: routePath,
            element: <Comp />,
        });
    }

    // 稳定排序：先短路径，再字典序
    routes.sort((a, b) => {
        const pa = (a.path as string) ?? "";
        const pb = (b.path as string) ?? "";
        if (pa.length !== pb.length) return pa.length - pb.length;
        return pa.localeCompare(pb);
    });

    return routes;
}

const routes: RouteObject[] = [
    { path: "/", element: <Navigate to="/dashboard" replace /> },

    ...buildFlatRoutes(),

    { path: "*", element: <div>404 Not Found</div> },
];

export default function Router() {
    const element = useRoutes(routes);
    return <Suspense fallback={null}>{element}</Suspense>;
}
