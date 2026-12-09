export type Role = 'admin' | 'member'

export interface Member {
  id: number
  name: string
  email: string
  color: string
  role: Role
  active: boolean
  createdAt: string
  keycloakLinked: boolean
}

export interface MeResponse {
  member: Member
  isAdmin: boolean
}

export interface MembersResponse {
  members: Member[]
}
