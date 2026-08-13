use axum::{
    extract::State,
    http::StatusCode,
    routing::{get, post},
    Json, Router,
};
use fastembed::{EmbeddingModel, InitOptions, TextEmbedding};
use serde::{Deserialize, Serialize};
use std::sync::Arc;
use tokio::net::TcpListener;

struct AppState {
    model: TextEmbedding,
}

#[derive(Deserialize)]
struct EmbedRequest {
    text: String,
}

#[derive(Serialize)]
struct EmbedResponse {
    vector: Vec<f32>,
}

#[derive(Serialize)]
struct HealthResponse {
    status: String,
    dim: usize,
}

async fn embed(
    State(state): State<Arc<AppState>>,
    Json(req): Json<EmbedRequest>,
) -> Result<Json<EmbedResponse>, (StatusCode, String)> {
    let docs = vec![req.text.as_str()];
    let embeddings = state
        .model
        .embed(docs, None)
        .map_err(|e| (StatusCode::INTERNAL_SERVER_ERROR, e.to_string()))?;

    let vector = embeddings
        .into_iter()
        .next()
        .ok_or_else(|| (StatusCode::INTERNAL_SERVER_ERROR, "no embedding returned".to_string()))?;

    Ok(Json(EmbedResponse {
        vector: vector.into_iter().map(|f| f as f32).collect(),
    }))
}

async fn health(_state: State<Arc<AppState>>) -> Json<HealthResponse> {
    Json(HealthResponse {
        status: "ok".to_string(),
        dim: 384, // all-MiniLM-L6-v2 output dim
    })
}

#[tokio::main]
async fn main() {
    let model = TextEmbedding::try_new(InitOptions::new(EmbeddingModel::AllMiniLML6V2))
        .expect("failed to load model");

    let state = Arc::new(AppState { model });

    let app = Router::new()
        .route("/embed", post(embed))
        .route("/health", get(health))
        .layer(tower_http::cors::CorsLayer::permissive())
        .with_state(state);

    let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
    let port = listener.local_addr().unwrap().port();

    // Print port for the Go client to read
    println!("PORT:{}", port);

    axum::serve(listener, app).await.unwrap();
}
