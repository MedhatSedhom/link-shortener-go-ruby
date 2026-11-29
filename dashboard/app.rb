# frozen_string_literal: true

require "securerandom"

require "sinatra/base"
require_relative "lib/shortener_client"

# Dashboard for creating short links and viewing click stats.
class Dashboard < Sinatra::Base
  set :client, ShortenerClient.new(ENV.fetch("SHORTENER_API", "http://localhost:8080"))
  set :views, File.join(__dir__, "views")
  enable :sessions
  set :session_secret, ENV.fetch("SESSION_SECRET") { SecureRandom.hex(64) }

  helpers do
    def h(text) = Rack::Utils.escape_html(text.to_s)
  end

  get "/" do
    begin
      @links = settings.client.list
    rescue ShortenerClient::Error => e
      @links = []
      @error = e.message
    end
    @total_clicks = @links.sum { |l| l["clicks"] }
    @flash = session.delete(:flash)
    erb :index
  end

  post "/links" do
    link = settings.client.create(url: params[:url].to_s.strip, code: params[:code])
    session[:flash] = "Created #{link['short_url']}"
    redirect "/"
  rescue ShortenerClient::Error => e
    session[:flash] = "Error: #{e.message}"
    redirect "/"
  end

  post "/links/:code/delete" do
    settings.client.delete(params[:code])
    session[:flash] = "Deleted #{params[:code]}"
    redirect "/"
  rescue ShortenerClient::Error => e
    session[:flash] = "Error: #{e.message}"
    redirect "/"
  end
end
