import { createRootRoute, Outlet } from '@tanstack/react-router'
export const Route=createRootRoute({component:()=> <Outlet/>,notFoundComponent:()=> <main className="p-10">Page not found. <a href="/">Go home</a></main>})
