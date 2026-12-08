import { useState, type FormEvent } from 'react'
import { Mail, Shield, KeyRound, Building2, LogOut, Bell, ChevronDown } from 'lucide-react'
import type { User, Organization } from '@/lib/api'
import { api } from '@/lib/api'
import { Sheet, SheetTrigger, SheetContent, SheetHeader, SheetTitle, SheetDescription } from '@/components/ui/sheet'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Separator } from '@/components/ui/separator'

type Props={user:User;organizations:Organization[];context:string;onContextChange:(value:string)=>void;onOrganizations:()=>void;onInbox:()=>void;onLogout:()=>void;onPasswordChanged:()=>void;busy:boolean}
export function ProfileSheet({user,organizations,context,onContextChange,onOrganizations,onInbox,onLogout,onPasswordChanged,busy}:Props){
 const [open,setOpen]=useState(false);const [passwordOpen,setPasswordOpen]=useState(false);const [saving,setSaving]=useState(false);const [error,setError]=useState('')
 const initials=user.name.split(' ').map(n=>n[0]).slice(0,2).join('').toUpperCase()
 const roles=[{value:'platform',label:user.role==='admin'?'Platform Admin':'User'},...organizations.map(o=>({value:o.id,label:`${o.role} · ${o.name}`}))]
 const role=roles.find(r=>r.value===context)?.label||roles[0].label
 async function changePassword(e:FormEvent<HTMLFormElement>){e.preventDefault();const data=Object.fromEntries(new FormData(e.currentTarget));setError('');if(data.newPassword!==data.confirmPassword){setError('Pengesahan kata laluan tidak sepadan.');return}setSaving(true);try{await api('/auth/change-password','POST',{currentPassword:data.currentPassword,newPassword:data.newPassword});setOpen(false);onPasswordChanged()}catch(e){setError((e as Error).message)}finally{setSaving(false)}}
 return <Sheet open={open} onOpenChange={value=>{setOpen(value);if(!value){setPasswordOpen(false);setError('')}}}>
 <SheetTrigger render={<Button variant="ghost" className="ml-auto mr-4 h-auto min-w-0 gap-3 py-2" aria-label="Buka profil pengguna"/>}>
 <div className="hidden min-w-0 text-right sm:block"><p className="max-w-64 truncate text-sm font-semibold uppercase">{user.name}</p><p className="max-w-64 truncate text-xs text-muted-foreground">{role}</p></div><Avatar className="size-9 rounded-lg"><AvatarFallback className="rounded-lg">{initials}</AvatarFallback></Avatar>
 </SheetTrigger>
 <SheetContent className="gap-6 overflow-y-auto data-[side=right]:w-full data-[side=right]:max-w-md data-[side=right]:sm:max-w-md">
 <SheetHeader className="border-b bg-muted/40 p-6 pr-14"><SheetTitle className="text-xl tracking-tight">Profil Pengguna</SheetTitle><SheetDescription>Urus peranan dan keselamatan akaun anda.</SheetDescription></SheetHeader>
 <div className="grid gap-4 px-5 pb-5"><div className="flex items-center gap-3"><Avatar className="size-14 rounded-xl"><AvatarFallback className="rounded-xl text-lg">{initials}</AvatarFallback></Avatar><div className="min-w-0"><p className="font-semibold break-words uppercase">{user.name}</p><p className="mt-1 flex items-center gap-2 text-sm text-muted-foreground"><Mail className="size-4 shrink-0"/><span className="break-all">{user.email}</span></p></div></div><Separator/>
 <div className="grid gap-2"><Label htmlFor="active-role" className="gap-2"><Shield className="size-4"/>Tukar Peranan</Label><div className="relative"><select id="active-role" value={context} disabled={roles.length===1} onChange={e=>onContextChange(e.target.value)} className="h-10 w-full appearance-none rounded-md border border-input bg-background pr-10 pl-3 text-sm focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-60">{roles.map(r=><option key={r.value} value={r.value}>{r.label}</option>)}</select><ChevronDown className="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-muted-foreground"/></div><p className="text-xs text-muted-foreground">{roles.length===1?'Anda mempunyai satu peranan.':'Pilih konteks platform atau peranan organisasi yang anda miliki.'}</p></div>
 <div className="grid gap-2"><Button variant="ghost" className="justify-start gap-3" onClick={()=>setPasswordOpen(!passwordOpen)} aria-expanded={passwordOpen}><KeyRound/>Tukar Kata Laluan</Button>
 {passwordOpen&&<form onSubmit={changePassword} className="grid gap-4 rounded-lg border p-4">{[['currentPassword','Kata laluan semasa'],['newPassword','Kata laluan baharu'],['confirmPassword','Sahkan kata laluan baharu']].map(([name,label])=><Label key={name} className="grid gap-2">{label}<Input name={name} type="password" autoComplete={name==='currentPassword'?'current-password':'new-password'} required minLength={name==='currentPassword'?1:12} maxLength={72}/></Label>)}<p className="text-xs text-muted-foreground">Minimum 12 aksara. Semua sesi akan ditamatkan selepas pertukaran.</p>{error&&<p role="alert" className="text-sm text-destructive">{error}</p>}<Button type="submit" disabled={saving}>{saving?'Menyimpan…':'Simpan kata laluan'}</Button></form>}
 <Button variant="ghost" className="justify-start gap-3" onClick={()=>{setOpen(false);onOrganizations()}}><Building2/>Organisasi Saya</Button>
 <Button variant="ghost" className="mt-2 justify-start gap-3 text-destructive hover:bg-destructive/10 hover:text-destructive" disabled={busy||saving} onClick={()=>{setOpen(false);onLogout()}}><LogOut/>Log Keluar</Button></div><Separator/>
 <div><h3 className="flex items-center gap-2 font-medium"><Bell className="size-4"/>Notifikasi Terkini</h3><p className="mt-3 text-sm text-muted-foreground">Fungsi notifikasi belum diaktifkan.</p><Button variant="link" className="mt-2 px-0" onClick={()=>{setOpen(false);onInbox()}}>Buka Peti Masuk</Button></div>
 </div></SheetContent></Sheet>
}
