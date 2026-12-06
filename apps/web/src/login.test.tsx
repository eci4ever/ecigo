// @vitest-environment jsdom
import { test, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Workspace } from './workspace'

test('clicking Sign in submits credentials and loads the session', async()=>{
 vi.stubGlobal('matchMedia',vi.fn(()=>({matches:false,addEventListener:vi.fn(),removeEventListener:vi.fn()})))
 let loggedIn=false
 const fetchMock=vi.fn(async(input:RequestInfo|URL,init?:RequestInit)=>{
  const path=String(input)
  if(path.endsWith('/auth/login')){loggedIn=true;return new Response(JSON.stringify({user:{id:'1',name:'Admin',email:'admin@example.test',role:'admin'}}))}
  if(path.endsWith('/auth/session'))return new Response(JSON.stringify(loggedIn?{user:{id:'1',name:'Admin',email:'admin@example.test',role:'admin'}}:{error:'Unauthorized'}),{status:loggedIn?200:401})
  return new Response('[]')
 })
 vi.stubGlobal('fetch',fetchMock)
 const client=new QueryClient({defaultOptions:{queries:{retry:false}}})
 render(<QueryClientProvider client={client}><Workspace/></QueryClientProvider>)
 const user=userEvent.setup()
 await user.type(await screen.findByLabelText('Email address'),'admin@example.test')
 await user.type(screen.getByLabelText('Password'),'test-password-123')
 await user.click(screen.getByRole('button',{name:/^Sign in$/}))
 await screen.findByText('Welcome to Ecigo')
 expect((screen.getByRole('combobox',{name:'Pilih modul'}) as HTMLSelectElement).value).toBe('students')
 expect(screen.getAllByRole('option').map(option=>option.textContent)).toEqual(['Pelajar'])
 expect(screen.getByRole('button',{name:'Pengurusan Pelajar'})).toBeDefined()
 await user.click(screen.getAllByRole('button',{name:/^Organizations$/})[0])
 await screen.findByRole('heading',{name:'Your organizations'})
 await user.click(screen.getAllByRole('button',{name:/^Organizations$/})[1])
 await screen.findByRole('heading',{name:'Platform organizations'})
 await user.click(screen.getByRole('button',{name:'Audit Log'}))
 await screen.findByText('No audit events recorded.')
 await user.click(screen.getByRole('button',{name:'Users'}))
 await screen.findByRole('heading',{name:'Platform users'})
 await user.click(screen.getByRole('button',{name:'Buka profil pengguna'}))
 await screen.findByRole('dialog')
 expect(screen.getByLabelText('Tukar Peranan')).toBeDefined()
 await user.click(screen.getByRole('button',{name:'Tukar Kata Laluan'}))
 expect(screen.getByLabelText('Kata laluan semasa')).toBeDefined()
 await user.click(screen.getByRole('button',{name:/^Close$/}))
 await user.click(screen.getAllByRole('button',{name:'Toggle Sidebar'}).find(button=>button.dataset.sidebar==='trigger')!)
 expect(document.querySelector('[data-state="collapsed"]')).not.toBeNull()
 expect(fetchMock.mock.calls.some(([url,init])=>String(url).endsWith('/auth/login')&&init?.method==='POST')).toBe(true)
 vi.unstubAllGlobals();client.clear()
})
