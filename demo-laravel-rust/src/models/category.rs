use laravel::model::{BelongsTo, model};

#[model(table = "category")]
pub struct Category {
    pub id: i64,
    pub parent_id: Option<i64>,
    pub name: String,

    #[belongs_to]
    pub parent: BelongsTo<Option<Category>>,
}
