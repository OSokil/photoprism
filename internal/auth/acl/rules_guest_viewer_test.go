package acl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGuestViewerRules(t *testing.T) {
	libraryResources := []Resource{
		ResourcePhotos,
		ResourceVideos,
		ResourceAlbums,
		ResourcePlaces,
		ResourceFolders,
		ResourceMoments,
		ResourceCalendar,
		ResourceLabels,
		ResourcePeople,
		ResourceFavorites,
	}

	requiredPerms := Permissions{
		AccessLibrary,
		AccessShared,
		ActionSearch,
		ActionView,
		ActionDownload,
	}

	forbiddenPerms := Permissions{
		FullAccess,
		AccessAll,
		AccessPrivate,
		ActionCreate,
		ActionUpdate,
		ActionDelete,
		ActionUpload,
		ActionShare,
		ActionManage,
	}

	for _, res := range libraryResources {
		assert.True(t, Rules.AllowAll(res, RoleGuest, requiredPerms), "guest should have library read access on %s", res)
		assert.True(t, Rules.DenyAll(res, RoleGuest, forbiddenPerms), "guest must not have privileged access on %s", res)
	}

	for _, res := range []Resource{ResourcePhotos, ResourceVideos, ResourceAlbums, ResourcePlaces} {
		assert.True(t, Rules.Allow(res, RoleGuest, ActionReact), "guest should keep react on %s", res)
	}

	assert.True(t, Rules.Deny(ResourceFiles, RoleGuest, AccessAll), "raw folder listing must stay blocked")
	assert.True(t, Rules.Deny(ResourceFiles, RoleGuest, AccessLibrary))
	assert.True(t, Rules.Deny(ResourcePhotos, RoleVisitor, AccessLibrary), "GrantDefaults must not be mutated")
	assert.True(t, Rules.Deny(ResourceAlbums, RoleVisitor, AccessLibrary), "GrantDefaults must not be mutated")
}
