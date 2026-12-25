use laravel::axum::extract::Query as RawQuery;
use laravel::axum::extract::rejection::QueryRejection;
use laravel::model::update;
use laravel::prelude::*;
use laravel::validation::Validate;
use serde::Deserialize;

use crate::models::{Category, Content};
use crate::responses::{ContentPageResponse, ContentResponse};

/// Laravel's own `Query` extractor replaces an invalid parameter with its default. This API rejects
/// it instead, so the query string is decoded strictly and then checked against the same rules.
#[derive(Deserialize, Validate)]
pub struct ListContents {
    #[serde(default = "first_page")]
    #[validate(min_value(1), max_value(1_000_000))]
    page: u64,
    #[serde(default = "default_size")]
    #[validate(min_value(1), max_value(100))]
    size: u64,
}

fn first_page() -> u64 {
    1
}

fn default_size() -> u64 {
    20
}

#[laravel::input(fills = Content)]
#[validate(anyone)]
pub struct UpdateContent {
    #[validate(required, max_length(1000))]
    content: String,
}

pub async fn index(
    query: Result<RawQuery<ListContents>, QueryRejection>,
) -> laravel::Result<Json<ContentPageResponse>> {
    let RawQuery(query) = query.map_err(|error| laravel::abort_with(400, error.body_text()))?;
    query.validate().await?;

    // Categories are at most 3 levels deep, and each level is one batched query.
    let contents = Content::query()
        .with(Content::category.with(Category::parent.with(Category::parent)))
        .order_by(Content::id)
        .for_page(query.page, query.size)
        .get()
        .await?;

    Ok(Json(ContentPageResponse {
        page: query.page,
        size: query.size,
        contents: contents.iter().map(Into::into).collect(),
    }))
}

pub async fn show(mut content: Content) -> laravel::Result<Json<ContentResponse>> {
    content
        .load(Content::category.with(Category::parent.with(Category::parent)))
        .await?;

    Ok(Json((&content).into()))
}

pub async fn update(
    mut content: Content,
    Valid(input): Valid<UpdateContent>,
) -> laravel::Result<Json<ContentResponse>> {
    update!(content { ..input }).await?;
    content
        .load(Content::category.with(Category::parent.with(Category::parent)))
        .await?;

    Ok(Json((&content).into()))
}
