import { Building2, GraduationCap, Users, Shield, ChevronsUpDown, Plus, Check, LogOut, ScrollText, ChevronDown, House, Inbox } from 'lucide-react'
import type { User, Organization } from '@/lib/api'
import { Sidebar, SidebarContent, SidebarFooter, SidebarHeader, SidebarRail, SidebarGroup, SidebarGroupLabel, SidebarMenu, SidebarMenuItem, SidebarMenuButton, useSidebar } from '@/components/ui/sidebar'
import { DropdownMenu, DropdownMenuContent, DropdownMenuTrigger, DropdownMenuGroup, DropdownMenuLabel, DropdownMenuItem, DropdownMenuSeparator } from '@/components/ui/dropdown-menu'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'

export type WorkspaceTab = 'home' | 'inbox' | 'students' | 'organizations' | 'members' | 'admin' | 'admin-organizations' | 'admin-audit'
type Props = { user:User; organizations:Organization[]; activeOrganization?:Organization; tab:WorkspaceTab; onNavigate:(tab:WorkspaceTab)=>void; onOrganizationChange:(id:string)=>void; onLogout:()=>void; busy:boolean }
export function AppSidebar({user,organizations,activeOrganization,tab,onNavigate,onOrganizationChange,onLogout,busy}:Props){
 const {isMobile,setOpenMobile}=useSidebar()
 function navigate(next:WorkspaceTab){onNavigate(next);if(isMobile)setOpenMobile(false)}
 const items=[{key:'organizations' as const,label:'Organizations',icon:Building2},{key:'members' as const,label:'Members',icon:Users}]
 const initials=user.name.split(' ').map(word=>word[0]).slice(0,2).join('').toUpperCase()
 return <Sidebar collapsible="icon" variant="inset">
 <SidebarHeader className="h-16 shrink-0 justify-center group-data-[collapsible=icon]:h-12"><SidebarMenu><SidebarMenuItem><DropdownMenu>
 <DropdownMenuTrigger render={<SidebarMenuButton size="lg" aria-label="Switch organization" className="data-open:bg-sidebar-accent"/>}>
 <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground"><GraduationCap className="size-4"/></div>
 <div className="grid flex-1 text-left text-sm leading-tight"><span className="truncate font-medium">{activeOrganization?.name||'Ecigo'}</span><span className="truncate text-xs text-muted-foreground">{activeOrganization?activeOrganization.role+' · TVET workspace':'Training management'}</span></div><ChevronsUpDown className="ml-auto size-4"/>
 </DropdownMenuTrigger><DropdownMenuContent align="start" side={isMobile?'bottom':'right'} className="min-w-64">
 <DropdownMenuGroup><DropdownMenuLabel>Training organizations</DropdownMenuLabel>{organizations.map(org=><DropdownMenuItem key={org.id} onClick={()=>{onOrganizationChange(org.id);if(isMobile)setOpenMobile(false)}}><Building2/><span className="flex-1 truncate">{org.name}</span>{org.id===activeOrganization?.id&&<Check className="size-4"/>}</DropdownMenuItem>)}</DropdownMenuGroup>
 <DropdownMenuSeparator/><DropdownMenuItem onClick={()=>navigate('organizations')}><Plus/>Create or join organization</DropdownMenuItem>
 </DropdownMenuContent></DropdownMenu></SidebarMenuItem></SidebarMenu></SidebarHeader>
 <SidebarContent>
 <SidebarGroup className="px-4 py-6 group-data-[collapsible=icon]:hidden">
 <div className="flex flex-col items-center gap-3 text-center">
 <Avatar className="size-20"><AvatarFallback className="text-2xl">{initials}</AvatarFallback></Avatar>
 <div className="w-full min-w-0"><p className="text-sm font-semibold break-words">{user.name}</p><p className="mt-1 break-all text-xs text-muted-foreground">{user.email}</p><p className="mt-2 text-xs capitalize text-muted-foreground">{activeOrganization?.role||user.role}{activeOrganization&&<> · {activeOrganization.name}</>}</p></div>
 </div>
 <label htmlFor="module-selector" className="mt-5 mb-2 text-xs font-medium text-muted-foreground">Modul</label>
 <div className="relative"><select id="module-selector" aria-label="Pilih modul" value="students" onChange={()=>navigate('students')} className="h-10 w-full appearance-none rounded-md border border-input bg-background py-2 pr-10 pl-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"><option value="students">Pelajar</option></select><ChevronDown aria-hidden="true" className="pointer-events-none absolute right-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"/></div>
 </SidebarGroup>
 <SidebarGroup><SidebarGroupLabel>Utama</SidebarGroupLabel><SidebarMenu>{[{key:'home' as const,label:'Laman Utama',icon:House},{key:'inbox' as const,label:'Peti Masuk',icon:Inbox}].map(({key,label,icon:Icon})=><SidebarMenuItem key={key}><SidebarMenuButton tooltip={label} isActive={tab===key} aria-current={tab===key?'page':undefined} onClick={()=>navigate(key)}><Icon/><span>{label}</span></SidebarMenuButton></SidebarMenuItem>)}</SidebarMenu></SidebarGroup>
 <SidebarGroup><SidebarGroupLabel>Pelajar</SidebarGroupLabel><SidebarMenu><SidebarMenuItem><SidebarMenuButton tooltip="Pengurusan Pelajar" isActive={tab==='students'} aria-current={tab==='students'?'page':undefined} onClick={()=>navigate('students')}><GraduationCap/><span>Pengurusan Pelajar</span></SidebarMenuButton></SidebarMenuItem></SidebarMenu></SidebarGroup>
 <SidebarGroup><SidebarGroupLabel>Organisasi</SidebarGroupLabel><SidebarMenu>{items.map(({key,label,icon:Icon})=><SidebarMenuItem key={key}><SidebarMenuButton tooltip={label} isActive={tab===key} aria-current={tab===key?'page':undefined} onClick={()=>navigate(key)}><Icon/><span>{label}</span></SidebarMenuButton></SidebarMenuItem>)}</SidebarMenu></SidebarGroup>
 {user.role==='admin'&&<SidebarGroup><SidebarGroupLabel>Platform Admin</SidebarGroupLabel><SidebarMenu>{[{key:'admin' as const,label:'Users',icon:Shield},{key:'admin-organizations' as const,label:'Organizations',icon:Building2},{key:'admin-audit' as const,label:'Audit Log',icon:ScrollText}].map(({key,label,icon:Icon})=><SidebarMenuItem key={key}><SidebarMenuButton tooltip={label} isActive={tab===key} aria-current={tab===key?'page':undefined} onClick={()=>navigate(key)}><Icon/><span>{label}</span></SidebarMenuButton></SidebarMenuItem>)}</SidebarMenu></SidebarGroup>}</SidebarContent>
 <SidebarFooter><SidebarMenu><SidebarMenuItem><DropdownMenu><DropdownMenuTrigger render={<SidebarMenuButton size="lg" aria-label="Account menu" className="data-open:bg-sidebar-accent"/>}>
 <Avatar className="size-8 rounded-lg"><AvatarFallback className="rounded-lg">{initials}</AvatarFallback></Avatar><div className="grid flex-1 text-left text-sm leading-tight"><span className="truncate font-medium">{user.name}</span><span className="truncate text-xs text-muted-foreground">{user.email}</span></div><ChevronsUpDown className="ml-auto size-4"/>
 </DropdownMenuTrigger><DropdownMenuContent side={isMobile?'bottom':'right'} align="end" className="min-w-56"><DropdownMenuGroup><DropdownMenuLabel><p>{user.name}</p><p className="font-normal text-muted-foreground">{user.email}</p><p className="mt-1 text-xs capitalize">{user.role}</p></DropdownMenuLabel></DropdownMenuGroup><DropdownMenuSeparator/><DropdownMenuItem disabled={busy} onClick={onLogout}><LogOut/>Sign out</DropdownMenuItem></DropdownMenuContent></DropdownMenu></SidebarMenuItem></SidebarMenu></SidebarFooter>
 <SidebarRail/>
 </Sidebar>
}
