package acl

import "maps"

// grantGuestViewer grants read-only access to the non-private library without
// permitting private items, edits, deletions, uploads, sharing, or management.
var grantGuestViewer = Grant{
	AccessLibrary:  true,
	AccessShared:   true,
	ActionSearch:   true,
	ActionView:     true,
	ActionDownload: true,
}

// grantGuestViewerReact matches grantGuestViewer and keeps reaction permissions
// on the resources that already allow RoleGuest to react.
var grantGuestViewerReact = Grant{
	AccessLibrary:  true,
	AccessShared:   true,
	ActionSearch:   true,
	ActionView:     true,
	ActionDownload: true,
	ActionReact:    true,
}

// init overrides RoleGuest grants in its own file so upstream edits to
// rules.go and grant.go stay conflict-free across rebases.
// Note: ResourceFiles intentionally keeps GrantViewShared (no AccessAll) so
// raw /api/v1/folders/* directory listings of private files remain blocked.
func init() {
	setGuestGrant := func(res Resource, grant Grant) {
		roles := maps.Clone(Rules[res])
		if roles == nil {
			roles = Roles{}
		}
		roles[RoleGuest] = grant
		Rules[res] = roles
	}

	for _, res := range []Resource{
		ResourcePhotos,
		ResourceVideos,
		ResourceAlbums,
		ResourcePlaces,
	} {
		setGuestGrant(res, grantGuestViewerReact)
	}

	for _, res := range []Resource{
		ResourceFolders,
		ResourceMoments,
		ResourceCalendar,
		ResourceLabels,
		ResourcePeople,
		ResourceFavorites,
	} {
		setGuestGrant(res, grantGuestViewer)
	}
}
