package database

import (
	"database/sql"
	_ "embed"
	"fmt"

	"github.com/knadh/goyesql/v2"
)

// Embed the queries.sql file into the binary
//
//go:embed queries.sql
var queriesSQL string

// Queries holds all parsed SQL queries
type Queries struct {
	parsed goyesql.Queries
}

// SitemapQueries holds prepared statements for sitemap operations
type SitemapQueries struct {
	GetAllContent    *sql.Stmt
	GetBlogPosts     *sql.Stmt
	GetPages         *sql.Stmt
	GetLastModified  *sql.Stmt
	GetContentCount  *sql.Stmt
}

// EmbeddingQueries holds prepared statements for embedding operations
type EmbeddingQueries struct {
	StoreVector       *sql.Stmt
	DeleteVector      *sql.Stmt
	GetAllContent     *sql.Stmt
	SimilaritySearch  *sql.Stmt
}

// AuthQueries holds prepared statements for auth operations
type AuthQueries struct {
	GetUserByID       *sql.Stmt
	GetUserByEmail    *sql.Stmt
	CreateUser        *sql.Stmt
	UpdateUserRole    *sql.Stmt
	ListAuthors       *sql.Stmt
	GetUserIDByEmail  *sql.Stmt
	CheckUserExists   *sql.Stmt
	ListUsers         *sql.Stmt
	CountUsers        *sql.Stmt
}

// TokenQueries holds prepared statements for API token operations
type TokenQueries struct {
	Create          *sql.Stmt
	ListByUser      *sql.Stmt
	GetByHash       *sql.Stmt
	Revoke          *sql.Stmt
	RevokeByID      *sql.Stmt
	UpdateLastUsed  *sql.Stmt
}

// ContentQueries holds prepared statements for content operations
type ContentQueries struct {
	Create                *sql.Stmt
	GetByID               *sql.Stmt
	GetBySlug             *sql.Stmt
	GetByRoute            *sql.Stmt
	GetHomepage           *sql.Stmt
	Delete                *sql.Stmt
	ClearHomepage         *sql.Stmt
	CheckSlugExists       *sql.Stmt
	ListBlogs             *sql.Stmt
	ListPages             *sql.Stmt
	ListAll               *sql.Stmt
	ListNavItems          *sql.Stmt
	SearchVector          *sql.Stmt
	GetCategories         *sql.Stmt
	GetTags               *sql.Stmt
	AssignCategory        *sql.Stmt
	AssignTag             *sql.Stmt
	ClearCategories       *sql.Stmt
	ClearTags             *sql.Stmt
	ReprocessGetAll       *sql.Stmt
	ReprocessUpdateHTML   *sql.Stmt
	TextSearch            *sql.Stmt
}

// CategoryQueries holds prepared statements for category operations
type CategoryQueries struct {
	Create                  *sql.Stmt
	GetByID                 *sql.Stmt
	GetBySlug               *sql.Stmt
	List                    *sql.Stmt
	Delete                  *sql.Stmt
	CheckSlugExists         *sql.Stmt
	GetChildren             *sql.Stmt
	DeleteContentRelations  *sql.Stmt
}

// TagQueries holds prepared statements for tag operations
type TagQueries struct {
	Create                  *sql.Stmt
	GetByID                 *sql.Stmt
	GetBySlug               *sql.Stmt
	List                    *sql.Stmt
	Delete                  *sql.Stmt
	CheckSlugExists         *sql.Stmt
	DeleteContentRelations  *sql.Stmt
	GetContentCount         *sql.Stmt
	GetPopular              *sql.Stmt
}

// MediaQueries holds prepared statements for media operations
type MediaQueries struct {
	Create           *sql.Stmt
	GetByID          *sql.Stmt
	List             *sql.Stmt
	Update           *sql.Stmt
	Delete           *sql.Stmt
	SetFeaturedImage *sql.Stmt
	SaveToDatabase   *sql.Stmt
	LoadThumbnails   *sql.Stmt
	SaveThumbnail    *sql.Stmt
}

// FeedQueries holds prepared statements for feed operations
type FeedQueries struct {
	GetRecentPosts       *sql.Stmt
	GetBlogPosts         *sql.Stmt
	GetCategoryPosts     *sql.Stmt
	GetTagPosts          *sql.Stmt
	GetLastBuildDate     *sql.Stmt
	GetPostCount         *sql.Stmt
	GetContentCategories *sql.Stmt
	GetImageEnclosure    *sql.Stmt
}

// SettingsQueries holds prepared statements for settings operations
type SettingsQueries struct {
	Get    *sql.Stmt
	Set    *sql.Stmt
	Delete *sql.Stmt
	List   *sql.Stmt
}

// NewQueries parses the embedded SQL queries
func NewQueries() (*Queries, error) {
	parsed, err := goyesql.ParseBytes([]byte(queriesSQL))
	if err != nil {
		return nil, fmt.Errorf("failed to parse SQL queries: %w", err)
	}

	return &Queries{parsed: parsed}, nil
}

// GetQuery returns a raw query string by name
func (q *Queries) GetQuery(name string) (string, error) {
	query, ok := q.parsed[name]
	if !ok {
		return "", fmt.Errorf("query not found: %s", name)
	}
	return query.Query, nil
}

// GetSitemapQueries prepares all sitemap queries
func (q *Queries) GetSitemapQueries(db *sql.DB) (*SitemapQueries, error) {
	sq := &SitemapQueries{}
	
	var err error
	if sq.GetAllContent, err = q.prepareStmt(db, "sitemap_get_all_content"); err != nil {
		return nil, err
	}
	if sq.GetBlogPosts, err = q.prepareStmt(db, "sitemap_get_blog_posts"); err != nil {
		return nil, err
	}
	if sq.GetPages, err = q.prepareStmt(db, "sitemap_get_pages"); err != nil {
		return nil, err
	}
	if sq.GetLastModified, err = q.prepareStmt(db, "sitemap_get_last_modified"); err != nil {
		return nil, err
	}
	if sq.GetContentCount, err = q.prepareStmt(db, "sitemap_get_content_count"); err != nil {
		return nil, err
	}
	
	return sq, nil
}

// GetEmbeddingQueries prepares all embedding queries
func (q *Queries) GetEmbeddingQueries(db *sql.DB) (*EmbeddingQueries, error) {
	eq := &EmbeddingQueries{}
	
	var err error
	if eq.StoreVector, err = q.prepareStmt(db, "embedding_store_vector"); err != nil {
		return nil, err
	}
	if eq.DeleteVector, err = q.prepareStmt(db, "embedding_delete_vector"); err != nil {
		return nil, err
	}
	if eq.GetAllContent, err = q.prepareStmt(db, "embedding_get_all_content"); err != nil {
		return nil, err
	}
	if eq.SimilaritySearch, err = q.prepareStmt(db, "embedding_similarity_search"); err != nil {
		return nil, err
	}
	
	return eq, nil
}

// GetAuthQueries prepares all auth queries
func (q *Queries) GetAuthQueries(db *sql.DB) (*AuthQueries, error) {
	aq := &AuthQueries{}
	
	var err error
	if aq.GetUserByID, err = q.prepareStmt(db, "auth_get_user_by_id"); err != nil {
		return nil, err
	}
	if aq.GetUserByEmail, err = q.prepareStmt(db, "auth_get_user_by_email"); err != nil {
		return nil, err
	}
	if aq.CreateUser, err = q.prepareStmt(db, "auth_create_user"); err != nil {
		return nil, err
	}
	if aq.UpdateUserRole, err = q.prepareStmt(db, "auth_update_user_role"); err != nil {
		return nil, err
	}
	if aq.ListAuthors, err = q.prepareStmt(db, "auth_list_authors"); err != nil {
		return nil, err
	}
	if aq.GetUserIDByEmail, err = q.prepareStmt(db, "auth_get_user_id_by_email"); err != nil {
		return nil, err
	}
	if aq.CheckUserExists, err = q.prepareStmt(db, "auth_check_user_exists"); err != nil {
		return nil, err
	}
	if aq.ListUsers, err = q.prepareStmt(db, "auth_list_users"); err != nil {
		return nil, err
	}
	if aq.CountUsers, err = q.prepareStmt(db, "auth_count_users"); err != nil {
		return nil, err
	}
	
	return aq, nil
}

// GetTokenQueries prepares all token queries
func (q *Queries) GetTokenQueries(db *sql.DB) (*TokenQueries, error) {
	tq := &TokenQueries{}
	
	var err error
	if tq.Create, err = q.prepareStmt(db, "token_create"); err != nil {
		return nil, err
	}
	if tq.ListByUser, err = q.prepareStmt(db, "token_list_by_user"); err != nil {
		return nil, err
	}
	if tq.GetByHash, err = q.prepareStmt(db, "token_get_by_hash"); err != nil {
		return nil, err
	}
	if tq.Revoke, err = q.prepareStmt(db, "token_revoke"); err != nil {
		return nil, err
	}
	if tq.RevokeByID, err = q.prepareStmt(db, "token_revoke_by_id"); err != nil {
		return nil, err
	}
	if tq.UpdateLastUsed, err = q.prepareStmt(db, "token_update_last_used"); err != nil {
		return nil, err
	}
	
	return tq, nil
}

// GetContentQueries prepares all content queries
func (q *Queries) GetContentQueries(db *sql.DB) (*ContentQueries, error) {
	cq := &ContentQueries{}
	
	var err error
	if cq.Create, err = q.prepareStmt(db, "content_create"); err != nil {
		return nil, err
	}
	if cq.GetByID, err = q.prepareStmt(db, "content_get_by_id"); err != nil {
		return nil, err
	}
	if cq.GetBySlug, err = q.prepareStmt(db, "content_get_by_slug"); err != nil {
		return nil, err
	}
	if cq.GetByRoute, err = q.prepareStmt(db, "content_get_by_route"); err != nil {
		return nil, err
	}
	if cq.GetHomepage, err = q.prepareStmt(db, "content_get_homepage"); err != nil {
		return nil, err
	}
	if cq.Delete, err = q.prepareStmt(db, "content_delete"); err != nil {
		return nil, err
	}
	if cq.ClearHomepage, err = q.prepareStmt(db, "content_clear_homepage"); err != nil {
		return nil, err
	}
	if cq.CheckSlugExists, err = q.prepareStmt(db, "content_check_slug_exists"); err != nil {
		return nil, err
	}
	if cq.ListBlogs, err = q.prepareStmt(db, "content_list_blogs"); err != nil {
		return nil, err
	}
	if cq.ListPages, err = q.prepareStmt(db, "content_list_pages"); err != nil {
		return nil, err
	}
	if cq.ListAll, err = q.prepareStmt(db, "content_list_all"); err != nil {
		return nil, err
	}
	if cq.ListNavItems, err = q.prepareStmt(db, "content_list_nav_items"); err != nil {
		return nil, err
	}
	if cq.SearchVector, err = q.prepareStmt(db, "content_search_vector"); err != nil {
		return nil, err
	}
	if cq.GetCategories, err = q.prepareStmt(db, "content_get_categories"); err != nil {
		return nil, err
	}
	if cq.GetTags, err = q.prepareStmt(db, "content_get_tags"); err != nil {
		return nil, err
	}
	if cq.AssignCategory, err = q.prepareStmt(db, "content_assign_category"); err != nil {
		return nil, err
	}
	if cq.AssignTag, err = q.prepareStmt(db, "content_assign_tag"); err != nil {
		return nil, err
	}
	if cq.ClearCategories, err = q.prepareStmt(db, "content_clear_categories"); err != nil {
		return nil, err
	}
	if cq.ClearTags, err = q.prepareStmt(db, "content_clear_tags"); err != nil {
		return nil, err
	}
	if cq.ReprocessGetAll, err = q.prepareStmt(db, "content_reprocess_get_all"); err != nil {
		return nil, err
	}
	if cq.ReprocessUpdateHTML, err = q.prepareStmt(db, "content_reprocess_update_html"); err != nil {
		return nil, err
	}
	if cq.TextSearch, err = q.prepareStmt(db, "content_text_search"); err != nil {
		return nil, err
	}
	
	return cq, nil
}

// GetCategoryQueries prepares all category queries
func (q *Queries) GetCategoryQueries(db *sql.DB) (*CategoryQueries, error) {
	catq := &CategoryQueries{}
	
	var err error
	if catq.Create, err = q.prepareStmt(db, "category_create"); err != nil {
		return nil, err
	}
	if catq.GetByID, err = q.prepareStmt(db, "category_get_by_id"); err != nil {
		return nil, err
	}
	if catq.GetBySlug, err = q.prepareStmt(db, "category_get_by_slug"); err != nil {
		return nil, err
	}
	if catq.List, err = q.prepareStmt(db, "category_list"); err != nil {
		return nil, err
	}
	if catq.Delete, err = q.prepareStmt(db, "category_delete"); err != nil {
		return nil, err
	}
	if catq.CheckSlugExists, err = q.prepareStmt(db, "category_check_slug_exists"); err != nil {
		return nil, err
	}
	if catq.GetChildren, err = q.prepareStmt(db, "category_get_children"); err != nil {
		return nil, err
	}
	if catq.DeleteContentRelations, err = q.prepareStmt(db, "category_delete_content_relations"); err != nil {
		return nil, err
	}
	
	return catq, nil
}

// GetTagQueries prepares all tag queries
func (q *Queries) GetTagQueries(db *sql.DB) (*TagQueries, error) {
	tq := &TagQueries{}
	
	var err error
	if tq.Create, err = q.prepareStmt(db, "tag_create"); err != nil {
		return nil, err
	}
	if tq.GetByID, err = q.prepareStmt(db, "tag_get_by_id"); err != nil {
		return nil, err
	}
	if tq.GetBySlug, err = q.prepareStmt(db, "tag_get_by_slug"); err != nil {
		return nil, err
	}
	if tq.List, err = q.prepareStmt(db, "tag_list"); err != nil {
		return nil, err
	}
	if tq.Delete, err = q.prepareStmt(db, "tag_delete"); err != nil {
		return nil, err
	}
	if tq.CheckSlugExists, err = q.prepareStmt(db, "tag_check_slug_exists"); err != nil {
		return nil, err
	}
	if tq.DeleteContentRelations, err = q.prepareStmt(db, "tag_delete_content_relations"); err != nil {
		return nil, err
	}
	if tq.GetContentCount, err = q.prepareStmt(db, "tag_get_content_count"); err != nil {
		return nil, err
	}
	if tq.GetPopular, err = q.prepareStmt(db, "tag_get_popular"); err != nil {
		return nil, err
	}
	
	return tq, nil
}

// GetMediaQueries prepares all media queries
func (q *Queries) GetMediaQueries(db *sql.DB) (*MediaQueries, error) {
	mq := &MediaQueries{}
	
	var err error
	if mq.Create, err = q.prepareStmt(db, "media_create"); err != nil {
		return nil, err
	}
	if mq.GetByID, err = q.prepareStmt(db, "media_get_by_id"); err != nil {
		return nil, err
	}
	if mq.List, err = q.prepareStmt(db, "media_list"); err != nil {
		return nil, err
	}
	if mq.Update, err = q.prepareStmt(db, "media_update"); err != nil {
		return nil, err
	}
	if mq.Delete, err = q.prepareStmt(db, "media_delete"); err != nil {
		return nil, err
	}
	if mq.SetFeaturedImage, err = q.prepareStmt(db, "media_set_featured_image"); err != nil {
		return nil, err
	}
	if mq.SaveToDatabase, err = q.prepareStmt(db, "media_save_to_database"); err != nil {
		return nil, err
	}
	if mq.LoadThumbnails, err = q.prepareStmt(db, "media_load_thumbnails"); err != nil {
		return nil, err
	}
	if mq.SaveThumbnail, err = q.prepareStmt(db, "media_save_thumbnail"); err != nil {
		return nil, err
	}
	
	return mq, nil
}

// GetFeedQueries prepares all feed queries
func (q *Queries) GetFeedQueries(db *sql.DB) (*FeedQueries, error) {
	fq := &FeedQueries{}
	
	var err error
	if fq.GetRecentPosts, err = q.prepareStmt(db, "feed_get_recent_posts"); err != nil {
		return nil, err
	}
	if fq.GetBlogPosts, err = q.prepareStmt(db, "feed_get_blog_posts"); err != nil {
		return nil, err
	}
	if fq.GetCategoryPosts, err = q.prepareStmt(db, "feed_get_category_posts"); err != nil {
		return nil, err
	}
	if fq.GetTagPosts, err = q.prepareStmt(db, "feed_get_tag_posts"); err != nil {
		return nil, err
	}
	if fq.GetLastBuildDate, err = q.prepareStmt(db, "feed_get_last_build_date"); err != nil {
		return nil, err
	}
	if fq.GetPostCount, err = q.prepareStmt(db, "feed_get_post_count"); err != nil {
		return nil, err
	}
	if fq.GetContentCategories, err = q.prepareStmt(db, "feed_get_content_categories"); err != nil {
		return nil, err
	}
	if fq.GetImageEnclosure, err = q.prepareStmt(db, "feed_get_image_enclosure"); err != nil {
		return nil, err
	}
	
	return fq, nil
}

// GetSettingsQueries prepares all settings queries
func (q *Queries) GetSettingsQueries(db *sql.DB) (*SettingsQueries, error) {
	sq := &SettingsQueries{}
	
	var err error
	if sq.Get, err = q.prepareStmt(db, "settings_get"); err != nil {
		return nil, err
	}
	if sq.Set, err = q.prepareStmt(db, "settings_set"); err != nil {
		return nil, err
	}
	if sq.Delete, err = q.prepareStmt(db, "settings_delete"); err != nil {
		return nil, err
	}
	if sq.List, err = q.prepareStmt(db, "settings_list"); err != nil {
		return nil, err
	}
	
	return sq, nil
}

// Helper function to prepare a statement
func (q *Queries) prepareStmt(db *sql.DB, name string) (*sql.Stmt, error) {
	query, err := q.GetQuery(name)
	if err != nil {
		return nil, fmt.Errorf("failed to get query %s: %w", name, err)
	}
	
	stmt, err := db.Prepare(query)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare query %s: %w", name, err)
	}
	
	return stmt, nil
}