package authz

import "github.com/dannyvelas/parkspot-backend/models"

// Resource is something in the system that an Action can be performed on.
type Resource string

const (
	Resident Resource = "resident"
	Permit   Resource = "permit"
	Visitor  Resource = "visitor"
	Car      Resource = "car"
)

// Action is something that can be done to a Resource.
type Action string

const (
	Create Action = "create"
	Read   Action = "read"
	Update Action = "update"
	Delete Action = "delete"
)

// Scope describes how broadly a role may perform an Action on a Resource.
type Scope int

const (
	None Scope = iota // not allowed at all
	Own               // allowed, but only on resources the actor owns
	Any               // allowed on any resource
)

type rule struct {
	role     models.Role
	resource Resource
	action   Action
}

// table is the single source of truth for who may do what to which
// resource. It is a direct translation of README.md's Authorization
// section; any rule not listed here defaults to None.
var table = map[rule]Scope{
	{models.AdminRole, Resident, Create}: Any,
	{models.AdminRole, Resident, Read}:   Any,
	{models.AdminRole, Resident, Update}: Any,
	{models.AdminRole, Resident, Delete}: Any,
	{models.AdminRole, Permit, Create}:   Any,
	{models.AdminRole, Permit, Read}:     Any,
	{models.AdminRole, Permit, Update}:   Any,
	{models.AdminRole, Permit, Delete}:   Any,
	{models.AdminRole, Visitor, Read}:    Any,
	{models.AdminRole, Car, Create}:      Any,
	{models.AdminRole, Car, Read}:        Any,
	{models.AdminRole, Car, Update}:      Any,
	{models.AdminRole, Car, Delete}:      Any,

	{models.SecurityRole, Resident, Read}: Any,
	{models.SecurityRole, Permit, Read}:   Any,
	{models.SecurityRole, Visitor, Read}:  Any,
	{models.SecurityRole, Car, Read}:      Any,

	{models.ResidentRole, Permit, Create}: Own,
	{models.ResidentRole, Permit, Read}:   Own,

	{models.ResidentRole, Visitor, Create}: Own,
	{models.ResidentRole, Visitor, Read}:   Own,
	{models.ResidentRole, Visitor, Update}: Own,
	{models.ResidentRole, Visitor, Delete}: Own,

	{models.ResidentRole, Car, Create}: Own,
	{models.ResidentRole, Car, Read}:   Own,
	{models.ResidentRole, Car, Update}: Own,
	{models.ResidentRole, Car, Delete}: Own,
}

// ScopeFor reports how broadly role may perform action on resource.
func ScopeFor(role models.Role, resource Resource, action Action) Scope {
	return table[rule{role, resource, action}]
}

// Owns reports whether actorID is the resident that a resource, whose
// owning resident is residentID, belongs to.
func Owns(actorID, residentID string) bool {
	return actorID != "" && actorID == residentID
}
