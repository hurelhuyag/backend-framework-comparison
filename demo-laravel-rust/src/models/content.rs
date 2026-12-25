use laravel::model::{BelongsTo, model};

use crate::models::Category;

#[model(table = "content")]
pub struct Content {
    pub id: i64,
    pub category_id: Option<i64>,
    pub content: String,

    #[belongs_to]
    pub category: BelongsTo<Option<Category>>,
}
