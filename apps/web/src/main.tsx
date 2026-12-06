import React from 'react'
import ReactDOM from 'react-dom/client'
import { RouterProvider, createRouter } from '@tanstack/react-router'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { routeTree } from './routeTree.gen'
import './index.css'
export const queryClient=new QueryClient({defaultOptions:{queries:{retry:false,staleTime:10000}}})
const router=createRouter({routeTree})
declare module '@tanstack/react-router' {interface Register {router:typeof router}}
ReactDOM.createRoot(document.getElementById('root')!).render(<React.StrictMode><QueryClientProvider client={queryClient}><RouterProvider router={router}/></QueryClientProvider></React.StrictMode>)
