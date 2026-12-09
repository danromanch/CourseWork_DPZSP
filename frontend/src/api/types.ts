export type Role = 'client' | 'admin'
export interface User { id: number; email: string; name: string; phone: string; photoUrl: string; preferences: string; role: Role }
export interface Hall { id: number; name: string; address: string; description: string; capacity: number }
export interface Trainer { id: number; name: string; bio: string }
export interface Section {
  id: number; name: string; sport: string; level: string; ageGroup: string; description: string
  hallId: number; trainerId: number | null; price: number; hallName: string; trainerName: string | null
}
export interface Session {
  id: number; kind: 'section' | 'hall'; sectionId: number | null; hallId: number; title: string
  startsAt: string; endsAt: string; capacity: number; price: number; isPool: boolean; taken: number; hallName: string
}
export type BookingStatus = 'pending' | 'confirmed' | 'cancelled' | 'completed'
export interface Booking {
  id: number; sessionId: number; status: BookingStatus; price: number; pointsEarned: number
  sessionTitle: string; startsAt: string; hallName: string; userEmail?: string; priceBreakdown?: string
}
export interface Membership { id: number; type: 'monthly' | 'corporate'; validUntil: string; price: number }
export interface LoyaltyCard { tier: 'standard' | 'premium' | 'corporate'; points: number }
export interface Promotion { id: number; title: string; percent: number; active: boolean }
export interface Notification { id: number; title: string; body: string; read: boolean; createdAt: string }
export interface Quote { price: number; basePrice: number; notes: string[] }
export interface Stats { users: number; bookings: number; revenue: number; topSections: { name: string; count: number }[] }
