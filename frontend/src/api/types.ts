export type Role = 'client' | 'admin'
export interface User { id: number; email: string; name: string; phone: string; photoUrl: string; preferences: string; role: Role }
export interface Hall {
  id: number; name: string; address: string; description: string; capacity: number
  loyaltyEnabled: boolean; priceFrom: number
}
export interface Trainer { id: number; name: string; bio: string }
export interface Section {
  id: number; name: string; sport: string; level: string; ageGroup: string; description: string
  hallId: number; trainerId: number | null; hallName: string; trainerName: string | null
  loyaltyEnabled: boolean; priceFrom: number
}
export interface Session {
  id: number; kind: 'section' | 'hall'; sectionId: number | null; hallId: number; title: string
  startsAt: string; endsAt: string; capacity: number; isPool: boolean; taken: number; hallName: string
  loyaltyEnabled: boolean
}
export type BookingStatus = 'pending' | 'confirmed' | 'cancelled' | 'completed'
export interface Booking {
  id: number; sessionId: number; status: BookingStatus; price: number; pointsEarned: number
  sessionTitle: string; startsAt: string; hallName: string; userEmail?: string; priceBreakdown?: string; tierName: string; paymentRef?: string; pointsUsed: number
}
export interface Tier {
  id: number; hallId: number | null; sectionId: number | null; name: string; perks: string; price: number; position: number
}
export interface LoyaltyCard { tier: 'standard' | 'premium' | 'corporate'; points: number }
export interface Promotion { id: number; title: string; percent: number; active: boolean }
export interface Notification { id: number; title: string; body: string; read: boolean; createdAt: string }
export interface MembershipPlan {
  id: number; hallId: number | null; sectionId: number | null; name: string
  kind: 'monthly' | 'corporate'; price: number; days: number; discountPercent: number
}
export interface UserMembership {
  id: number; planId: number; planName: string; kind: string; place: string
  discountPercent: number; price: number; validFrom: string; validUntil: string
}
export interface Quote { price: number; maxPoints: number; notes: string[]; session: Session; tier: Tier }
export interface PayCard { number: string; expiry: string; cvc: string; holder: string }
export interface Stats { users: number; bookings: number; revenue: number; topSections: { name: string; count: number }[] }
